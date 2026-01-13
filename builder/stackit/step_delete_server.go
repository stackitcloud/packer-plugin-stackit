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
	Token     string
}

func (s *StepDeleteServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepDeleteServer] [Run] ")

	serverID, _ := state.Get(stateKeyServerID).(string)
	if serverID == "" {
		ui.Message("Nothing to do - no server_id")
		return multistep.ActionContinue
	}

	cli, err := iaas.NewAPIClient(
		config.WithToken(s.Token),
	)
	if err != nil {
		err = fmt.Errorf("[IaaS API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Deleting server " + serverID + " …")

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeleteServer(ctxWithResp, s.ProjectID, s.Region, serverID).Execute(); err != nil {
		err = fmt.Errorf("[IaaS API] DeleteServer(%s): %w", serverID, err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	// Wait for async project request if request id header is present
	if httpResp != nil {
		if reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(ctx, cli, s.ProjectID, s.Region, reqID).
				WaitWithContext(ctx); err != nil {
				err = fmt.Errorf("[IaaS API] wait delete server: %w", err)
				state.Put("error", err)
				ui.Error(err.Error())
				return multistep.ActionHalt
			}
		}
	}

	// Prevent StepCreateServer.Cleanup from trying to delete again
	state.Put(stateKeyServerID, "")

	ui.Say("Server deleted.")
	return multistep.ActionContinue
}

func (s *StepDeleteServer) Cleanup(state multistep.StateBag) {
	// No-op: deletion is done in Run(). On failure, StepCreateServer.Cleanup remains as fallback.
}
