package stackit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepAttachPublicIP struct {
	ProjectID string
	Region    string
	Token     string
}

func (s *StepAttachPublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	serverID, _ := state.Get(stateKeyServerID).(string)
	publicIPID, _ := state.Get(stateKeyPublicIPID).(string)
	if serverID == "" || publicIPID == "" {
		err := fmt.Errorf("missing server_id (%q) or public_ip_id (%q) in state", serverID, publicIPID)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	cli, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		err = fmt.Errorf("[iaas API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say(fmt.Sprintf("Querying NICs via ListServerNics for server %q …", serverID))
	nicList, lerr := cli.ListServerNics(ctx, s.ProjectID, serverID).Execute()
	if lerr != nil {
		err := fmt.Errorf("[iaas API] ListServerNics: %w", lerr)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if b, mErr := json.MarshalIndent(nicList, "", "  "); mErr == nil {
		ui.Message("[DEBUG] ListServerNics response:\n" + string(b))
	}

	if nicList == nil || nicList.Items == nil || len(*nicList.Items) == 0 {
		err := fmt.Errorf("server %s has no NICs according to ListServerNics; aborting attach", serverID)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	nics := *nicList.Items
	primary := nics[0]
	if primary.Id != nil {
		state.Put(stateKeyPrimaryNICID, *primary.Id)
		ui.Message("primary_nic_id: " + *primary.Id)
	}
	if primary.NetworkId != nil {
		state.Put(stateKeyPrimaryNetworkID, *primary.NetworkId)
		ui.Message("primary_network_id: " + *primary.NetworkId)
	}
	if primary.Ipv4 != nil {
		state.Put(stateKeyPrivateIPAddr, *primary.Ipv4)
		ui.Message("private_ip: " + *primary.Ipv4)
	}

	ui.Say(fmt.Sprintf("Attaching Public IP %q to server %q …", publicIPID, serverID))

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.AddPublicIpToServer(ctxWithResp, s.ProjectID, serverID, publicIPID).Execute(); err != nil {
		err = fmt.Errorf("[iaas API] AddPublicIpToServer: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if httpResp != nil {
		if reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(context.Background(), cli, s.ProjectID, reqID).
				WaitWithContext(context.Background()); err != nil {
				err = fmt.Errorf("[iaas API] wait attach public ip: %w", err)
				state.Put("error", err)
				ui.Error(err.Error())
				return multistep.ActionHalt
			}
		}
	}

	if pip, perr := cli.GetPublicIP(ctx, s.ProjectID, publicIPID).Execute(); perr == nil && pip != nil {
		if pip.Ip != nil && *pip.Ip != "" {
			state.Put(stateKeyPublicIPAddr, *pip.Ip)
			ui.Message("public ip: " + *pip.Ip)
		} else if b, mErr := json.MarshalIndent(pip, "", "  "); mErr == nil {
			ui.Message("[DEBUG] GetPublicIP response (no Ip yet):\n" + string(b))
		}
	}

	ui.Say("Public IP attached.")
	return multistep.ActionContinue
}

func (s *StepAttachPublicIP) Cleanup(state multistep.StateBag) {}

func firstHeader(h http.Header, key string) string {
	vals := h.Values(key)
	if len(vals) > 0 {
		return vals[0]
	}
	return ""
}
