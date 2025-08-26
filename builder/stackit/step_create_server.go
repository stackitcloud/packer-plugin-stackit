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
}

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

	payload := iaas.CreateServerPayload{
		Name:             utils.Ptr(s.ServerName),
		AvailabilityZone: utils.Ptr(s.AvailabilityZone),
		MachineType:      utils.Ptr(s.MachineType),
		BootVolume: &iaas.CreateServerPayloadBootVolume{
			Size: utils.Ptr(s.BootVolumeSizeGB),
			Source: &iaas.BootVolumeSource{
				Id:   utils.Ptr(s.ImageID),
				Type: utils.Ptr("image"),
			},
		},
	}

	server, err := iaasClient.CreateServer(ctx, s.ProjectID).
		CreateServerPayload(payload).Execute()
	if err != nil {
		err = fmt.Errorf("[iaas API] CreateServer: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if server.Id == nil {
		err = fmt.Errorf("[iaas API] CreateServer returned nil ID")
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
