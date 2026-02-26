package stackit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepAttachPublicIP struct {
	ProjectID string
	Region    string
}

func (s *StepAttachPublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepAttachPublicIP] ")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	serverID, _ := state.Get(StateKeyServerID).(string)
	publicIPID, _ := state.Get(StateKeyPublicIPID).(string)
	if serverID == "" || publicIPID == "" {
		err := fmt.Errorf("missing server_id (%q) or public_ip_id (%q) in state", serverID, publicIPID)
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

	ui.Say(fmt.Sprintf("Querying NICs for server %q...", serverID))
	nicList, lerr := cli.ListServerNICs(ctx, s.ProjectID, s.Region, serverID).Execute()
	if lerr != nil {
		err := fmt.Errorf("error listing server NICs: %w", lerr)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if nicList == nil || nicList.Items == nil || len(*nicList.Items) == 0 {
		err := fmt.Errorf("server %s has no NICs according to ListServerNics; aborting attach", serverID)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	nics := *nicList.Items
	primary := nics[0]
	if primary.Id != nil {
		state.Put(StateKeyPrimaryNICID, *primary.Id)
		ui.Message(fmt.Sprintf("Primary NIC ID: %s", *primary.Id))
	}
	if primary.NetworkId != nil {
		state.Put(StateKeyPrimaryNetworkID, *primary.NetworkId)
		ui.Message(fmt.Sprintf("Primary Network ID: %s", *primary.NetworkId))
	}
	if primary.Ipv4 != nil {
		state.Put(StateKeyPrivateIP, *primary.Ipv4)
		ui.Message(fmt.Sprintf("Private IP: %s", *primary.Ipv4))
	}

	ui.Say(fmt.Sprintf("Attaching Public IP %q to server %q...", publicIPID, serverID))

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.AddPublicIpToServer(ctxWithResp, s.ProjectID, s.Region, serverID, publicIPID).Execute(); err != nil {
		err = fmt.Errorf("error attaching public IP: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(context.Background(), cli, s.ProjectID, s.Region, reqID).
				WaitWithContext(context.Background()); err != nil {
				err = fmt.Errorf("error waiting for public IP attachment: %w", err)
				state.Put(StateKeyError, err)
				ui.Error(err.Error())
				return multistep.ActionHalt
			}
		}
	}

	if pip, perr := cli.GetPublicIP(ctx, s.ProjectID, s.Region, publicIPID).Execute(); perr == nil && pip != nil {
		if pip.Ip != nil && *pip.Ip != "" {
			state.Put(StateKeyPublicIP, *pip.Ip)
			ui.Message(fmt.Sprintf("Public IP: %s", *pip.Ip))
		} else if b, mErr := json.MarshalIndent(pip, "", "  "); mErr == nil {
			ui.Message(fmt.Sprintf("[DEBUG] GetPublicIP response (no Ip yet):\n%s", string(b)))
		}
	}

	ui.Say("Public IP attached.")
	return multistep.ActionContinue
}

func (s *StepAttachPublicIP) Cleanup(state multistep.StateBag) {}
