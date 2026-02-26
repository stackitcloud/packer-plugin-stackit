package stackit

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepDeleteServer struct {
	ProjectID string
	Region    string
}

func (s *StepDeleteServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepDeleteServer] ")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	serverID, _ := state.Get(StateKeyServerID).(string)
	if serverID == "" {
		ui.Message("Nothing to do - no server_id")
		return multistep.ActionContinue
	}

	cli, err := iaas.NewAPIClient(config.WithServiceAccountKeyPath(serviceAccountKeyPath))
	if err != nil {
		err = fmt.Errorf("error creating IaaS API client: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say(fmt.Sprintf("Deleting server %s...", serverID))

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeleteServer(ctxWithResp, s.ProjectID, s.Region, serverID).Execute(); err != nil {
		err = fmt.Errorf("error deleting server (%s): %w", serverID, err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(ctx, cli, s.ProjectID, s.Region, reqID).
				WaitWithContext(ctx); err != nil {
				err = fmt.Errorf("error waiting for server deletion: %w", err)
				state.Put(StateKeyError, err)
				ui.Error(err.Error())
				return multistep.ActionHalt
			}
		}
	}

	state.Put(StateKeyServerID, "")

	ui.Say("Server deleted.")
	return multistep.ActionContinue
}

func (s *StepDeleteServer) Cleanup(state multistep.StateBag) {
}
