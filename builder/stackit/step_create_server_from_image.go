package stackit

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

const (
	stateKeyTestServerID = "test_server_id"
)

type StepTestCreateServerFromImage struct {
	ProjectID string
	Region    string
	Token     string

	NetworkID        string
	AvailabilityZone string
	MachineType      string

	ServerNamePrefix string
	BootVolumeSizeGB int64
	SmokeWait        time.Duration
}

func (s *StepTestCreateServerFromImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepTestCreateServerFromImage] [Run] ")

	imageID, _ := state.Get(stateKeyImageID).(string)
	if imageID == "" {
		err := fmt.Errorf("missing state key: %s", stateKeyImageID)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if s.ProjectID == "" || s.Region == "" || s.Token == "" {
		err := fmt.Errorf("missing ProjectID / Region / Token in StepTestCreateServerFromImage")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if s.NetworkID == "" || len(s.NetworkID) < 36 {
		err := fmt.Errorf("network_id is empty/invalid")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if s.AvailabilityZone == "" || s.MachineType == "" {
		err := fmt.Errorf("missing availability_zone or machine_type")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		err = fmt.Errorf("[IaaS API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	prefix := s.ServerNamePrefix
	if prefix == "" {
		prefix = "packer-test"
	}
	name := fmt.Sprintf("%s-%s", prefix, time.Now().UTC().Format("20060102T150405Z"))

	size := s.BootVolumeSizeGB
	if size <= 0 {
		size = 10
	}

	ui.Say(fmt.Sprintf("Creating TEST server from image %q …", imageID))

	payload := iaas.CreateServerPayload{
		Name:             utils.Ptr(name),
		AvailabilityZone: utils.Ptr(s.AvailabilityZone),
		MachineType:      utils.Ptr(s.MachineType),
		Networking: &iaas.CreateServerPayloadGetNetworkingArgType{
			CreateServerNetworking: &iaas.CreateServerNetworking{
				NetworkId: utils.Ptr(s.NetworkID),
			},
		},
		BootVolume: &iaas.CreateServerPayloadGetBootVolumeArgType{
			Size:                utils.Ptr(int64(size)),
			DeleteOnTermination: utils.Ptr(true), // test server: volume soll mit gelöscht werden
			Source: &iaas.BootVolumeSource{
				Id:   utils.Ptr(imageID),
				Type: utils.Ptr("image"),
			},
		},
	}

	srv, err := cli.CreateServer(ctx, s.ProjectID, s.Region).CreateServerPayload(payload).Execute()
	if err != nil {
		err = fmt.Errorf("[IaaS API] CreateServer(test): %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if srv == nil || srv.Id == nil || *srv.Id == "" {
		err = fmt.Errorf("[IaaS API] CreateServer(test) returned empty ID")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	testServerID := *srv.Id
	state.Put(stateKeyTestServerID, testServerID)
	ui.Message("test_server_id: " + testServerID)

	_, err = wait.CreateServerWaitHandler(ctx, cli, s.ProjectID, s.Region, testServerID).WaitWithContext(ctx)
	if err != nil {
		err = fmt.Errorf("[IaaS API] wait test server ready: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Test server is ready")

	if s.SmokeWait > 0 {
		ui.Message(fmt.Sprintf("Smoke wait %s …", s.SmokeWait))
		sleepOrCancel(ctx, s.SmokeWait)
	}

	if err := deleteServerAndWait(ctx, ui, cli, s.ProjectID, s.Region, testServerID); err != nil {
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(stateKeyTestServerID, "")

	ui.Say("Test server deleted")
	return multistep.ActionContinue
}

func (s *StepTestCreateServerFromImage) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepTestCreateServerFromImage] [Cleanup] ")

	testServerID, _ := state.Get(stateKeyTestServerID).(string)
	if testServerID == "" {
		ui.Message("Nothing to do - no test_server_id")
		return
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		ui.Message("Cannot create client: " + err.Error())
		return
	}

	if err := deleteServerAndWait(context.Background(), ui, cli, s.ProjectID, s.Region, testServerID); err != nil {
		ui.Message("cleanup delete test server: " + err.Error())
		return
	}

	state.Put(stateKeyTestServerID, "")
	ui.Say("Test server deleted (cleanup).")
}

func deleteServerAndWait(ctx context.Context, ui interface {
	Say(string)
	Message(string)
}, cli *iaas.APIClient, projectID, region, serverID string) error {
	ui.Say("Deleting test server " + serverID + " …")

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeleteServer(ctxWithResp, projectID, region, serverID).Execute(); err != nil {
		return fmt.Errorf("[IaaS API] DeleteServer(test=%s): %w", serverID, err)
	}

	if httpResp != nil {
		if reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader); reqID != "" {
			ui.Message("request_id: " + reqID)
			if _, err := wait.ProjectRequestWaitHandler(ctx, cli, projectID, region, reqID).WaitWithContext(ctx); err != nil {
				return fmt.Errorf("[IaaS API] wait delete test server: %w", err)
			}
		}
	}
	return nil
}
