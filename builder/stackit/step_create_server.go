// builder/stackit/step_create_server.go
package stackit

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepCreateServer struct {
	ProjectID        string
	Region           string
	Token            string
	ServerName       string
	AvailabilityZone string
	MachineType      string
	ImageID          string
	BootVolumeSizeGB int64
	NetworkID        string
	SecurityGroupID  string
}

const (
	stateKeyServerID         = "server_id"
	stateKeyBootVolumeID     = "boot_volume_id"
	stateKeyPrimaryNICID     = "primary_nic_id"
	stateKeyPrimaryNetworkID = "primary_network_id"
	stateKeyPublicIPAddr     = "public_ip"
	stateKeyPrivateIPAddr    = "private_ip"
)

func (s *StepCreateServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	ui.Say("Creating STACKIT server…")

	iaasClient, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		err = fmt.Errorf("[iaas API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	var keypairName *string
	if v, ok := state.GetOk(stateKeyKeypairName); ok {
		if n, _ := v.(string); n != "" {
			keypairName = &n
			ui.Message("using keypair: " + n)
		}
	}

	if s.NetworkID == "" || len(s.NetworkID) < 36 {
		err := fmt.Errorf("network_id is empty/invalid; bitte gültige Netzwerk-UUID setzen")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	payload := iaas.CreateServerPayload{
		Name:             utils.Ptr(s.ServerName),
		AvailabilityZone: utils.Ptr(s.AvailabilityZone),
		MachineType:      utils.Ptr(s.MachineType),
		Networking: &iaas.CreateServerPayloadNetworking{
			CreateServerNetworking: &iaas.CreateServerNetworking{
				NetworkId: utils.Ptr(s.NetworkID),
			},
		},
		BootVolume: &iaas.CreateServerPayloadBootVolume{
			Size:                utils.Ptr(s.BootVolumeSizeGB),
			DeleteOnTermination: utils.Ptr(true),
			Source: &iaas.BootVolumeSource{
				Id:   utils.Ptr(s.ImageID),
				Type: utils.Ptr("image"),
			},
		},
		KeypairName: keypairName,
	}

	if s.SecurityGroupID != "" {
		sg := []string{s.SecurityGroupID}
		payload.SecurityGroups = &sg
	}

	server, err := iaasClient.CreateServer(ctx, s.ProjectID).
		CreateServerPayload(payload).Execute()
	if err != nil {
		err = fmt.Errorf("[iaas API] CreateServer: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if server == nil || server.Id == nil || *server.Id == "" {
		err = fmt.Errorf("[iaas API] CreateServer returned nil/empty ID")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	ui.Message(fmt.Sprintf("server id: %s", *server.Id))

	server, err = wait.CreateServerWaitHandler(ctx, iaasClient, s.ProjectID, *server.Id).WaitWithContext(ctx)
	if err != nil {
		err = fmt.Errorf("[iaas API] wait create: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if server.BootVolume != nil && server.BootVolume.Id != nil {
		state.Put("boot_volume_id", *server.BootVolume.Id)
	}

	state.Put("server_id", *server.Id)
	ui.Say("STACKIT server created and ready")
	return multistep.ActionContinue
}

func (s *StepCreateServer) Cleanup(state multistep.StateBag) {
}
