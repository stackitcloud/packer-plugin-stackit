package stackit

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepStopServer struct {
	ProjectID string
	Region    string
	Token     string
}

func (s *StepStopServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepStopServer] [Run] ")
	serverID, _ := state.Get("server_id").(string)

	cli, err := iaas.NewAPIClient(config.WithRegion(s.Region), config.WithToken(s.Token))
	if err != nil {
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Stopping server before imaging…")
	if err := cli.StopServer(ctx, s.ProjectID, serverID).Execute(); err != nil {
		state.Put("error", fmt.Errorf("StopServer: %w", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if _, err := wait.StopServerWaitHandler(ctx, cli, s.ProjectID, serverID).WaitWithContext(ctx); err != nil {
		state.Put("error", fmt.Errorf("wait stop: %w", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	ui.Say("Server is stopped")
	return multistep.ActionContinue
}

func (s *StepStopServer) Cleanup(state multistep.StateBag) {
	// Not needed
}
