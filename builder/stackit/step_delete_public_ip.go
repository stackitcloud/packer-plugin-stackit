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

type StepDeletePublicIP struct {
	ProjectID string
	Region    string
	Token     string
}

func (s *StepDeletePublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)
	ipID, _ := state.Get(stateKeyPublicIPID).(string)
	if ipID == "" {
		ui.Message("[cleanup] delete-public-ip: nothing to do (no public_ip_id)")
		return multistep.ActionContinue
	}

	cli, err := iaas.NewAPIClient(config.WithRegion(s.Region), config.WithToken(s.Token))
	if err != nil {
		ui.Message("[cleanup] delete-public-ip: cannot create client: " + err.Error())
		return multistep.ActionContinue
	}

	ui.Say("Deleting Public IP " + ipID + " …")

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeletePublicIP(ctxWithResp, s.ProjectID, ipID).Execute(); err != nil {
		ui.Message("[cleanup] delete-public-ip: " + err.Error())
		return multistep.ActionContinue
	}

	if httpResp != nil {
		if reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(context.Background(), cli, s.ProjectID, reqID).
				WaitWithContext(context.Background()); err != nil {
				ui.Message("[cleanup] delete-public-ip wait: " + err.Error())
			}
		}
	}

	ui.Say("Public IP deleted.")
	return multistep.ActionContinue
}

func (s *StepDeletePublicIP) Cleanup(state multistep.StateBag) {}
