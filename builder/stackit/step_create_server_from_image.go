package stackit

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

const stateKeyTestServerID = "test_server_id"

const (
	testServerNamePrefix = "packer-test"
	testBootVolumeSizeGB = int64(10)
)

type StepTestCreateServerFromImage struct {
	ProjectID string
	Region    string
	Token     string

	NetworkID        string
	AvailabilityZone string
	MachineType      string
}

func (s *StepTestCreateServerFromImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepTestCreateServerFromImage] ")

	imageID, _ := state.Get(stateKeyImageID).(string)
	imageID = strings.TrimSpace(imageID)
	if imageID == "" {
		return halt(state, ui, fmt.Errorf("missing state key: %s", stateKeyImageID))
	}

	if err := s.validate(); err != nil {
		return halt(state, ui, err)
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		return halt(state, ui, fmt.Errorf("[IaaS API] creating client: %w", err))
	}

	name := fmt.Sprintf("%s-%s", testServerNamePrefix, time.Now().UTC().Format("20060102T150405Z"))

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
			Size:                utils.Ptr(testBootVolumeSizeGB),
			DeleteOnTermination: utils.Ptr(true),
			Source: &iaas.BootVolumeSource{
				Id:   utils.Ptr(imageID),
				Type: utils.Ptr("image"),
			},
		},
	}

	srv, err := cli.CreateServer(ctx, s.ProjectID, s.Region).CreateServerPayload(payload).Execute()
	if err != nil {
		return halt(state, ui, fmt.Errorf("[IaaS API] CreateServer(test): %w", err))
	}
	if srv == nil || srv.Id == nil || strings.TrimSpace(*srv.Id) == "" {
		return halt(state, ui, fmt.Errorf("[IaaS API] CreateServer(test) returned empty ID"))
	}

	testServerID := strings.TrimSpace(*srv.Id)
	state.Put(stateKeyTestServerID, testServerID)
	ui.Message("test_server_id: " + testServerID)

	if _, err := wait.CreateServerWaitHandler(ctx, cli, s.ProjectID, s.Region, testServerID).WaitWithContext(ctx); err != nil {
		return halt(state, ui, fmt.Errorf("[IaaS API] wait test server ready: %w", err))
	}

	ui.Say("Test server is ready")

	if defaultSmokeWait > 0 {
		ui.Message(fmt.Sprintf("Smoke wait %s …", defaultSmokeWait))
		if err := sleepOrCancelErr(ctx, defaultSmokeWait); err != nil {
			return halt(state, ui, err)
		}
	}

	if err := deleteServerAndWait(ctx, ui, cli, s.ProjectID, s.Region, testServerID); err != nil {
		return halt(state, ui, err)
	}

	state.Put(stateKeyTestServerID, "")
	ui.Say("Test server deleted")
	return multistep.ActionContinue
}

func (s *StepTestCreateServerFromImage) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepTestCreateServerFromImage] [Cleanup] ")

	testServerID, _ := state.Get(stateKeyTestServerID).(string)
	testServerID = strings.TrimSpace(testServerID)
	if testServerID == "" {
		return
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		ui.Message("cleanup: cannot create client: " + err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := deleteServerAndWait(ctx, ui, cli, s.ProjectID, s.Region, testServerID); err != nil {
		ui.Message("cleanup: delete test server: " + err.Error())
		return
	}

	state.Put(stateKeyTestServerID, "")
	ui.Say("Test server deleted (cleanup).")
}

func (s *StepTestCreateServerFromImage) validate() error {
	if strings.TrimSpace(s.ProjectID) == "" || strings.TrimSpace(s.Region) == "" || strings.TrimSpace(s.Token) == "" {
		return fmt.Errorf("missing ProjectID/Region/Token in StepTestCreateServerFromImage")
	}
	networkID := strings.TrimSpace(s.NetworkID)
	if networkID == "" {
		return fmt.Errorf("network_id is empty")
	}
	if strings.TrimSpace(s.AvailabilityZone) == "" {
		return fmt.Errorf("missing availability_zone")
	}
	if strings.TrimSpace(s.MachineType) == "" {
		return fmt.Errorf("missing machine_type")
	}
	return nil
}

func deleteServerAndWait(
	ctx context.Context,
	ui interface {
		Say(string)
		Message(string)
	},
	cli *iaas.APIClient,
	projectID, region, serverID string,
) error {
	ui.Say("Deleting test server " + serverID + " …")

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeleteServer(ctxWithResp, projectID, region, serverID).Execute(); err != nil {
		return fmt.Errorf("[IaaS API] DeleteServer(test=%s): %w", serverID, err)
	}

	if httpResp == nil {
		return nil
	}

	reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader)
	if reqID == "" {
		return nil
	}

	ui.Message("request_id: " + reqID)

	if _, err := wait.ProjectRequestWaitHandler(ctx, cli, projectID, region, reqID).WaitWithContext(ctx); err != nil {
		return fmt.Errorf("[IaaS API] wait delete test server: %w", err)
	}

	return nil
}

func sleepOrCancelErr(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
