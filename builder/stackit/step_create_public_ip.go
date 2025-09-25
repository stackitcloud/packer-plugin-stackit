package stackit

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

const stateKeyPublicIPID = "public_ip_id"

type StepCreatePublicIP struct {
	ProjectID string
	Region    string
	Token     string
}

func (s *StepCreatePublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreatePublicIP] [Run] ")
	ui.Say("Creating Public IP …")

	cli, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		err = fmt.Errorf("[IaaS API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	req := cli.CreatePublicIP(ctx, s.ProjectID)
	payload := iaas.CreatePublicIPPayload{}
	req = req.CreatePublicIPPayload(payload)

	ip, err := req.Execute()
	if err != nil {
		err = fmt.Errorf("[IaaS API] CreatePublicIP: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if ip == nil || ip.Id == nil || *ip.Id == "" {
		err = fmt.Errorf("[IaaS API] CreatePublicIP returned no ID")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(stateKeyPublicIPID, *ip.Id)
	ui.Message("Public IP id: " + *ip.Id)

	if ip.Ip != nil && *ip.Ip != "" {
		state.Put("public_ip", *ip.Ip)
		ui.Message("public ip: " + *ip.Ip)
	}

	return multistep.ActionContinue
}

func (s *StepCreatePublicIP) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepCreatePublicIP] [Cleanup] ")

	ipID, _ := state.Get(stateKeyPublicIPID).(string)
	if ipID == "" {
		ui.Message("nothing to do - no public_ip_id")
		return
	}

	cli, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		ui.Message("cannot create client: " + err.Error())
		return
	}

	ui.Say("Deleting Public IP " + ipID + " …")

	var httpResp *http.Response
	ctx := runtime.WithCaptureHTTPResponse(context.Background(), &httpResp)

	if err := cli.DeletePublicIP(ctx, s.ProjectID, ipID).Execute(); err != nil {
		ui.Message("delete failed: " + err.Error())
		return
	}

	status := 0
	if httpResp != nil {
		status = httpResp.StatusCode
	}
	reqID := ""
	if httpResp != nil {
		reqID = firstHeader(httpResp.Header, wait.XRequestIDHeader)
	}

	if status == http.StatusAccepted && reqID != "" {
		if _, err := wait.ProjectRequestWaitHandler(context.Background(), cli, s.ProjectID, reqID).
			WaitWithContext(context.Background()); err != nil {
			if !strings.Contains(strings.ToLower(err.Error()), "resource not found") {
				ui.Message("create-public-ip wait: " + err.Error())
			} else {
				ui.Message("create-public-ip wait: trace not found (treating as done)")
			}
		}
	} else {
		ui.Message("create-public-ip: no async wait needed")
	}

	ui.Say("Public IP deleted.")
}
