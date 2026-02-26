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

type StepCreatePublicIP struct {
	ProjectID string
	Region    string
}

func (s *StepCreatePublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreatePublicIP] ")
	ui.Say("Creating Public IP...")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	cli, err := iaas.NewAPIClient(
		config.WithServiceAccountKeyPath(serviceAccountKeyPath),
	)
	if err != nil {
		err = fmt.Errorf("error creating IaaS API client: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	req := cli.CreatePublicIP(ctx, s.ProjectID, s.Region)
	payload := iaas.CreatePublicIPPayload{}
	req = req.CreatePublicIPPayload(payload)

	ip, err := req.Execute()
	if err != nil {
		err = fmt.Errorf("error creating Public IP: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if ip == nil || ip.Id == nil || *ip.Id == "" {
		err = fmt.Errorf("CreatePublicIP returned no ID")
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(StateKeyPublicIPID, *ip.Id)
	ui.Message(fmt.Sprintf("Public IP ID: %s", *ip.Id))

	if ip.Ip != nil && *ip.Ip != "" {
		state.Put(StateKeyPublicIP, *ip.Ip)
		ui.Message(fmt.Sprintf("Public IP Address: %s", *ip.Ip))
	}

	return multistep.ActionContinue
}

func (s *StepCreatePublicIP) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepCreatePublicIP] ")

	ipID, _ := state.Get(StateKeyPublicIPID).(string)
	if ipID == "" {
		return
	}

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		ui.Error(fmt.Sprintf("missing %s in state", StateKeyServiceAccountKeyPath))
		return
	}

	cli, err := iaas.NewAPIClient(
		config.WithServiceAccountKeyPath(serviceAccountKeyPath),
	)
	if err != nil {
		ui.Error(fmt.Sprintf("Error creating client for cleanup: %s", err))
		return
	}

	ui.Say(fmt.Sprintf("Deleting Public IP %s...", ipID))

	var httpResp *http.Response
	ctx := runtime.WithCaptureHTTPResponse(context.Background(), &httpResp)

	if err := cli.DeletePublicIP(ctx, s.ProjectID, s.Region, ipID).Execute(); err != nil {
		ui.Error(fmt.Sprintf("Error deleting Public IP: %s", err))
		return
	}

	status := 0
	if httpResp != nil {
		status = httpResp.StatusCode
	}
	reqID := ""
	if httpResp != nil {
		reqID = httpResp.Header.Get(wait.XRequestIDHeader)
	}

	if status == http.StatusAccepted && reqID != "" {
		if _, err := wait.ProjectRequestWaitHandler(context.Background(), cli, s.ProjectID, s.Region, reqID).
			WaitWithContext(context.Background()); err != nil {
			if !strings.Contains(strings.ToLower(err.Error()), "resource not found") {
				ui.Error(fmt.Sprintf("Error waiting for Public IP deletion: %s", err))
			} else {
				ui.Message("Public IP deletion request trace not found (treating as done)")
			}
		}
	} else {
		ui.Message("No async wait needed for Public IP deletion")
	}

	ui.Say("Public IP deleted.")
}
