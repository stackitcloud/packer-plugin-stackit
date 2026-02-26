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
}

func (s *StepStopServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepStopServer] ")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	serverID, _ := state.Get(StateKeyServerID).(string)
	if serverID == "" {
		err := fmt.Errorf("missing server_id in state")
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	cli, err := iaas.NewAPIClient(config.WithServiceAccountKeyPath(serviceAccountKeyPath))
	if err != nil {
		err = fmt.Errorf("error creating IaaS API client: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say(fmt.Sprintf("Stopping server %s before imaging...", serverID))

	if err := cli.StopServer(ctx, s.ProjectID, s.Region, serverID).Execute(); err != nil {
		err = fmt.Errorf("error stopping server: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if _, err := wait.StopServerWaitHandler(ctx, cli, s.ProjectID, s.Region, serverID).WaitWithContext(ctx); err != nil {
		err = fmt.Errorf("error waiting for server stop: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Server stopped")
	return multistep.ActionContinue
}

func (s *StepStopServer) Cleanup(state multistep.StateBag) {
}
