

package stackit

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	commonsteps "github.com/hashicorp/packer-plugin-sdk/multistep/commonsteps"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
)

const BuilderId = "stackit.builder"

const (
	defaultSmokeBootVolumeSizeGB int64         = 10
	defaultSmokeWait             time.Duration = 10 * time.Second
)

type Config struct {
	common.PackerConfig `mapstructure:",squash"`

	NetworkID        string `mapstructure:"network_id"`
	ProjectID        string `mapstructure:"project_id"`
	Region           string `mapstructure:"region"`
	Token            string `mapstructure:"token"`
	ServerName       string `mapstructure:"server_name"`
	AvailabilityZone string `mapstructure:"availability_zone"`
	MachineType      string `mapstructure:"machine_type"`
	ImageID          string `mapstructure:"image_id"`
	BootVolumeSizeGB int64  `mapstructure:"boot_volume_size"`
	SecurityGroupID  string `mapstructure:"security_group_id"`
	ImageName        string `mapstructure:"image_name"`

	Comm        communicator.Config `mapstructure:",squash"`
	KeyPairName string              `mapstructure:"keypair_name"`
}

type Builder struct {
	config Config
	runner multistep.Runner
}

func (b *Builder) ConfigSpec() hcldec.ObjectSpec {
	return b.config.FlatMapstructure().HCL2Spec()
}

func setIfEmptyFromEnv(dst *string, envKey string) {
	if *dst != "" {
		return
	}
	if v := os.Getenv(envKey); v != "" {
		*dst = v
	}
}

func (b *Builder) Prepare(raws ...interface{}) ([]string, []string, error) {
	if err := config.Decode(&b.config, &config.DecodeOpts{
		PluginType:  "packer.builder.stackit",
		Interpolate: true,
	}, raws...); err != nil {
		return nil, nil, err
	}

	setIfEmptyFromEnv(&b.config.Token, "STACKIT_TOKEN")

	var errs *packer.MultiError
	if b.config.Token == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("token is required"))
	}
	if b.config.ProjectID == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("project_id is required"))
	}
	if b.config.Region == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("region is required"))
	}
	if b.config.NetworkID == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("network_id is required"))
	}
	if b.config.AvailabilityZone == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("availability_zone is required"))
	}
	if b.config.MachineType == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("machine_type is required"))
	}
	if b.config.ImageID == "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("image_id is required"))
	}
	if b.config.BootVolumeSizeGB <= 0 {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("boot_volume_size must be greater than 0"))
	}

	if errs != nil && len(errs.Errors) > 0 {
		return nil, nil, errs
	}

	return nil, nil, nil
}

func (b *Builder) Run(ctx context.Context, ui packer.Ui, hook packer.Hook) (packer.Artifact, error) {
	steps := []multistep.Step{
		&communicator.StepSSHKeyGen{
			CommConf:            &b.config.Comm,
			SSHTemporaryKeyPair: b.config.Comm.SSHTemporaryKeyPair,
		},
		&StepImportKeypair{
			Region:      b.config.Region,
			Token:       b.config.Token,
			KeypairName: b.config.KeyPairName,
			Comm:        &b.config.Comm,
		},
		&StepCreateServer{
			NetworkID:        b.config.NetworkID,
			ProjectID:        b.config.ProjectID,
			Region:           b.config.Region,
			Token:            b.config.Token,
			ServerName:       b.config.ServerName,
			AvailabilityZone: b.config.AvailabilityZone,
			MachineType:      b.config.MachineType,
			ImageID:          b.config.ImageID,
			BootVolumeSizeGB: b.config.BootVolumeSizeGB,
			SecurityGroupID:  b.config.SecurityGroupID,
		},
		&StepCreatePublicIP{
			ProjectID: b.config.ProjectID,
			Region:    b.config.Region,
			Token:     b.config.Token,
		},
		&StepAttachPublicIP{
			ProjectID: b.config.ProjectID,
			Region:    b.config.Region,
			Token:     b.config.Token,
		},
		&communicator.StepConnect{
			Config:    &b.config.Comm,
			Host:      CommHostFromState(),
			SSHConfig: b.config.Comm.SSHConfigFunc(),
		},
		new(commonsteps.StepProvision),

		&StepStopServer{
			ProjectID: b.config.ProjectID,
			Region:    b.config.Region,
			Token:     b.config.Token,
		},

		&StepDeleteServer{
			ProjectID: b.config.ProjectID,
			Region:    b.config.Region,
			Token:     b.config.Token,
		},

		&StepCreateImage{
			ProjectID: b.config.ProjectID,
			Region:    b.config.Region,
			Token:     b.config.Token,
			ImageName: b.config.ImageName,
		},

		&StepTestCreateServerFromImage{
			ProjectID: b.config.ProjectID,
			Region:    b.config.Region,
			Token:     b.config.Token,

			NetworkID:        b.config.NetworkID,
			AvailabilityZone: b.config.AvailabilityZone,
			MachineType:      b.config.MachineType,
		},

		&commonsteps.StepCleanupTempKeys{
			Comm: &b.config.Comm,
		},
	}

	state := new(multistep.BasicStateBag)
	state.Put("hook", hook)
	state.Put("ui", ui)

	b.runner = commonsteps.NewRunner(steps, b.config.PackerConfig, ui)
	b.runner.Run(ctx, state)

	if err, ok := state.GetOk(StateKeyError); ok {
		return nil, err.(error)
	}

	imageID, _ := state.Get(StateKeyImageID).(string)
	artifact := &Artifact{
		StateData: map[string]interface{}{
			StateKeyImageID: imageID,
		},
	}
	return artifact, nil
}
