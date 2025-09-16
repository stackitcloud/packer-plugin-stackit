package stackit

import (
	"context"
	"net/http"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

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
	ui := state.Get("ui").(packer.Ui)
	serverID, _ := state.Get(stateKeyServerID).(string)
	if serverID == "" {
		ui.Message("[cleanup] delete-server: nothing to do (no server_id)")
		return multistep.ActionContinue
	}

	cli, err := iaas.NewAPIClient(config.WithRegion(s.Region), config.WithToken(s.Token))
	if err != nil {
		ui.Message("[cleanup] delete-server: cannot create client: " + err.Error())
		return multistep.ActionContinue
	}

	ui.Say("Deleting server " + serverID + " …")

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeleteServer(ctxWithResp, s.ProjectID, serverID).Execute(); err != nil {
		ui.Message("[cleanup] delete-server: " + err.Error())
		return multistep.ActionContinue
	}

	if httpResp != nil {
		if reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(context.Background(), cli, s.ProjectID, reqID).
				WaitWithContext(context.Background()); err != nil {
				ui.Message("[cleanup] delete-server wait: " + err.Error())
			}
		}
	}

	ui.Say("Server deleted.")
	return multistep.ActionContinue
}

func (s *StepDeleteServer) Cleanup(state multistep.StateBag) {}
