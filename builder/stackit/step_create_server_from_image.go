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

const testBootVolumeSizeGB = int64(10)

type StepTestCreateServerFromImage struct {
	ProjectID string
	Region    string

	NetworkID        string
	AvailabilityZone string
	MachineType      string
}

func (s *StepTestCreateServerFromImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepTestCreateServerFromImage] ")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	imageID, _ := state.Get(StateKeyImageID).(string)
	imageID = strings.TrimSpace(imageID)
	if imageID == "" {
		err := fmt.Errorf("missing state key: %s", StateKeyImageID)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if err := s.validate(); err != nil {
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

	imageName, _ := state.Get(StateKeyImageName).(string)
	name := fmt.Sprintf("%s-test-server", imageName)

	ui.Say(fmt.Sprintf("Creating TEST server from image %q...", imageID))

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
		err = fmt.Errorf("error creating test server: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if srv == nil || srv.Id == nil || strings.TrimSpace(*srv.Id) == "" {
		err = fmt.Errorf("test server creation returned empty ID")
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	testServerID := strings.TrimSpace(*srv.Id)
	state.Put(StateKeyTestServerID, testServerID)
	ui.Message(fmt.Sprintf("Test Server ID: %s", testServerID))

	if _, err := wait.CreateServerWaitHandler(ctx, cli, s.ProjectID, s.Region, testServerID).WaitWithContext(ctx); err != nil {
		err = fmt.Errorf("error waiting for test server readiness: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Test server is ready")

	if defaultSmokeWait > 0 {
		ui.Message(fmt.Sprintf("Smoke wait %s ...", defaultSmokeWait))
		if err := sleepOrCancelErr(ctx, defaultSmokeWait); err != nil {
			state.Put(StateKeyError, err)
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
	}

	if err := deleteServerAndWait(ctx, ui, cli, s.ProjectID, s.Region, testServerID); err != nil {
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(StateKeyTestServerID, "")
	ui.Say("Test server deleted")
	return multistep.ActionContinue
}

func (s *StepTestCreateServerFromImage) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepTestCreateServerFromImage] ")

	testServerID, _ := state.Get(StateKeyTestServerID).(string)
	testServerID = strings.TrimSpace(testServerID)
	if testServerID == "" {
		return
	}

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		ui.Error(fmt.Sprintf("missing %s in state", StateKeyServiceAccountKeyPath))
		return
	}

	cli, err := iaas.NewAPIClient(config.WithServiceAccountKeyPath(serviceAccountKeyPath))
	if err != nil {
		ui.Error(fmt.Sprintf("Error creating client for cleanup: %s", err))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := deleteServerAndWait(ctx, ui, cli, s.ProjectID, s.Region, testServerID); err != nil {
		ui.Error(fmt.Sprintf("Error deleting test server: %s", err))
		return
	}

	state.Put(StateKeyTestServerID, "")
	ui.Say("Test server deleted (cleanup).")
}

func (s *StepTestCreateServerFromImage) validate() error {
	if strings.TrimSpace(s.ProjectID) == "" || strings.TrimSpace(s.Region) == "" {
		return fmt.Errorf("missing ProjectID/Region in StepTestCreateServerFromImage")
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
		Error(string)
	},
	cli *iaas.APIClient,
	projectID, region, serverID string,
) error {
	ui.Say(fmt.Sprintf("Deleting test server %s...", serverID))

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := cli.DeleteServer(ctxWithResp, projectID, region, serverID).Execute(); err != nil {
		return fmt.Errorf("error deleting test server (%s): %w", serverID, err)
	}

	if httpResp == nil {
		return nil
	}

	reqID := httpResp.Header.Get(wait.XRequestIDHeader)
	if reqID == "" {
		return nil
	}

	if _, err := wait.ProjectRequestWaitHandler(ctx, cli, projectID, region, reqID).WaitWithContext(ctx); err != nil {
		return fmt.Errorf("error waiting for test server deletion: %w", err)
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
