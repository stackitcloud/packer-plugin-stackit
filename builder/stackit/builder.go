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

	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/steps"
)

const BuilderId = "stackit.builder"

const (
	StateKeyServiceAccountKeyPath = "service_account_key_path"
)

//go:generate packer-sdc mapstructure-to-hcl2 -type Config
type Config struct {
	common.PackerConfig `mapstructure:",squash"`

	NetworkID        string            `mapstructure:"network_id"`
	ProjectID        string            `mapstructure:"project_id"`
	Region           string            `mapstructure:"region"`
	AvailabilityZone string            `mapstructure:"availability_zone"`
	MachineType      string            `mapstructure:"machine_type"`
	ImageID          string            `mapstructure:"image_id"`
	BootVolumeSizeGB int64             `mapstructure:"boot_volume_size"`
	SecurityGroupID  string            `mapstructure:"security_group_id"`
	ImageName        string            `mapstructure:"image_name"`
	Labels           map[string]string `mapstructure:"labels"`
	UserData         string            `mapstructure:"user_data"`

	ServiceAccountKeyPath string `mapstructure:"service_account_key_path"`
	Endpoint              string `mapstructure:"endpoint"`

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

func (b *Builder) Prepare(raws ...interface{}) ([]string, []string, error) {
	if err := config.Decode(&b.config, &config.DecodeOpts{
		PluginType:  "packer.builder.stackit",
		Interpolate: true,
	}, raws...); err != nil {
		return nil, nil, err
	}

	// Environment variable fallbacks
	if b.config.ServiceAccountKeyPath == "" {
		b.config.ServiceAccountKeyPath = os.Getenv("STACKIT_SERVICE_ACCOUNT_KEY_PATH")
	}
	if b.config.ProjectID == "" {
		b.config.ProjectID = os.Getenv("STACKIT_PROJECT_ID")
	}
	if b.config.Region == "" {
		b.config.Region = os.Getenv("STACKIT_REGION")
	}
	if b.config.AvailabilityZone == "" {
		b.config.AvailabilityZone = os.Getenv("STACKIT_AVAILABILITY_ZONE")
	}
	if b.config.Endpoint == "" {
		if ep := os.Getenv("STACKIT_ENDPOINT"); ep != "" {
			b.config.Endpoint = ep
		} else {
			b.config.Endpoint = os.Getenv("STACKIT_IAAS_ENDPOINT")
		}
	}

	var errors *packer.MultiError
	if b.config.ServiceAccountKeyPath == "" {
		errors = packer.MultiErrorAppend(errors, fmt.Errorf("service_account_key_path is required"))
	}
	if b.config.ProjectID == "" {
		errors = packer.MultiErrorAppend(errors, fmt.Errorf("project_id is required"))
	}
	if b.config.Region == "" {
		b.config.Region = "eu01"
	}
	if b.config.AvailabilityZone == "" {
		b.config.AvailabilityZone = "eu01-1"
	}
	if b.config.MachineType == "" {
		b.config.MachineType = "g1.1"
	}
	if b.config.BootVolumeSizeGB <= 0 {
		b.config.BootVolumeSizeGB = 4
	}
	if b.config.Comm.SSHUsername == "" {
		b.config.Comm.SSHUsername = "ubuntu"
	}

	if b.config.ImageID == "" {
		errors = packer.MultiErrorAppend(errors, fmt.Errorf("image_id is required"))
	}

	if es := b.config.Comm.Prepare(nil); len(es) > 0 {
		errors = packer.MultiErrorAppend(errors, es...)
	}

	if errors != nil && len(errors.Errors) > 0 {
		return nil, nil, errors
	}

	if b.config.ImageName == "" {
		b.config.ImageName = fmt.Sprintf("packer-%s", time.Now().UTC().Format("20060102T150405Z"))
	}

	return nil, nil, nil
}

func (b *Builder) Run(ctx context.Context, ui packer.Ui, hook packer.Hook) (packer.Artifact, error) {
	service, err := iaas.NewStackitService(b.config.ServiceAccountKeyPath, b.config.ProjectID, b.config.Region, b.config.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Stackit service: %w", err)
	}

	steps := []multistep.Step{
		&communicator.StepSSHKeyGen{
			CommConf:            &b.config.Comm,
			SSHTemporaryKeyPair: b.config.Comm.SSHTemporaryKeyPair,
		},
		&steps.ImportKeypair{
			Service:    service,
			ConfigName: b.config.KeyPairName,
			Comm:       &b.config.Comm,
		},
		&steps.CreateNetwork{
			Service:  service,
			ConfigID: b.config.NetworkID,
		},
		&steps.CreateSecurityGroup{
			Service:  service,
			ConfigID: b.config.SecurityGroupID,
		},
		&steps.CreateServer{
			Service:          service,
			ServerName:       b.config.ImageName + "-server",
			AvailabilityZone: b.config.AvailabilityZone,
			MachineType:      b.config.MachineType,
			ImageID:          b.config.ImageID,
			BootVolumeSizeGB: b.config.BootVolumeSizeGB,
			UserData:         b.config.UserData,
		},
		&steps.CreatePublicIP{
			Service: service,
		},
		&steps.AttachPublicIP{
			Service: service,
		},
		&communicator.StepConnect{
			Config:    &b.config.Comm,
			Host:      CommHostFromState(),
			SSHConfig: b.config.Comm.SSHConfigFunc(),
		},
		new(commonsteps.StepProvision),

		&steps.StopServer{
			Service: service,
		},
		&steps.DeleteServer{
			Service: service,
		},
		&steps.CreateImage{
			Service:     service,
			ImageName:   b.config.ImageName,
			BaseImageID: b.config.ImageID,
			Labels:      b.config.Labels,
		},
		&commonsteps.StepCleanupTempKeys{
			Comm: &b.config.Comm,
		},
	}

	state := new(multistep.BasicStateBag)
	state.Put("hook", hook)
	state.Put("ui", ui)
	state.Put("image_name", b.config.ImageName)

	b.runner = commonsteps.NewRunner(steps, b.config.PackerConfig, ui)
	b.runner.Run(ctx, state)

	if err, ok := state.GetOk("error"); ok {
		return nil, err.(error)
	}

	imageID, _ := state.Get("image_id").(string)
	artifact := &Artifact{
		StateData: map[string]interface{}{
			"image_id": imageID,
		},
	}
	return artifact, nil
}

func CommHostFromState() func(multistep.StateBag) (string, error) {
	return func(state multistep.StateBag) (string, error) {
		if v, ok := state.GetOk("public_ip"); ok {
			if ip, _ := v.(string); ip != "" {
				return ip, nil
			}
		}
		if v, ok := state.GetOk("private_ip"); ok {
			if ip, _ := v.(string); ip != "" {
				return ip, nil
			}
		}
		return "", fmt.Errorf("no SSH host in state (public_ip/private_ip)")
	}
}
