package stackit

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepCreateServer struct {
	ProjectID        string
	Region           string
	ServerName       string
	AvailabilityZone string
	MachineType      string
	ImageID          string
	BootVolumeSizeGB int64
}

func (s *StepCreateServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreateServer] ")
	ui.Say("Creating server...")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	iaasClient, err := iaas.NewAPIClient(
		config.WithServiceAccountKeyPath(serviceAccountKeyPath),
	)
	if err != nil {
		err = fmt.Errorf("error creating IaaS API client: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	var keypairName *string
	if v, ok := state.GetOk(StateKeyKeypairName); ok {
		if n, _ := v.(string); n != "" {
			keypairName = &n
			ui.Message(fmt.Sprintf("Using keypair: %s", n))
		}
	}

	networkID, _ := state.Get("network_id").(string)
	if networkID == "" || len(networkID) < 36 {
		err := fmt.Errorf("network_id is empty or invalid")
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	payload := iaas.CreateServerPayload{
		Name:             utils.Ptr(s.ServerName),
		AvailabilityZone: utils.Ptr(s.AvailabilityZone),
		MachineType:      utils.Ptr(s.MachineType),
		Networking: &iaas.CreateServerPayloadGetNetworkingArgType{
			CreateServerNetworking: &iaas.CreateServerNetworking{
				NetworkId: utils.Ptr(networkID),
			},
		},
		BootVolume: &iaas.CreateServerPayloadGetBootVolumeArgType{
			Size:                utils.Ptr(s.BootVolumeSizeGB),
			DeleteOnTermination: utils.Ptr(false),
			Source: &iaas.BootVolumeSource{
				Id:   utils.Ptr(s.ImageID),
				Type: utils.Ptr("image"),
			},
		},
		KeypairName: keypairName,
	}

	securityGroupID, _ := state.Get("security_group_id").(string)
	if securityGroupID != "" {
		payload.SecurityGroups = &[]string{securityGroupID}
	}

	server, err := iaasClient.CreateServer(ctx, s.ProjectID, s.Region).
		CreateServerPayload(payload).Execute()
	if err != nil {
		err = fmt.Errorf("error creating server: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if server == nil || server.Id == nil || *server.Id == "" {
		err = fmt.Errorf("server creation returned nil or empty ID")
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	ui.Message(fmt.Sprintf("Server created with ID: %s", *server.Id))
	ui.Message("Waiting for server to become ready...")

	server, err = wait.CreateServerWaitHandler(ctx, iaasClient, s.ProjectID, s.Region, *server.Id).WaitWithContext(ctx)
	if err != nil {
		err = fmt.Errorf("error waiting for server creation: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if server.BootVolume != nil && server.BootVolume.Id != nil {
		state.Put(StateKeyBootVolumeID, *server.BootVolume.Id)
	}

	state.Put(StateKeyServerID, *server.Id)
	ui.Say("Server is ready")
	return multistep.ActionContinue
}

func (s *StepCreateServer) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepCreateServer] ")

	serverID, _ := state.Get(StateKeyServerID).(string)
	bootVolumeID, _ := state.Get(StateKeyBootVolumeID).(string)

	if serverID == "" && bootVolumeID == "" {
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

	if serverID != "" {
		ui.Say(fmt.Sprintf("Cleaning up server %s...", serverID))

		var httpResp *http.Response
		ctxWithResp := runtime.WithCaptureHTTPResponse(context.Background(), &httpResp)

		if err := cli.DeleteServer(ctxWithResp, s.ProjectID, s.Region, serverID).Execute(); err != nil {
			ui.Error(fmt.Sprintf("Error deleting server: %s", err))
		} else if httpResp != nil {
			if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
				if _, err := wait.ProjectRequestWaitHandler(
					context.Background(), cli, s.ProjectID, s.Region, reqID,
				).WaitWithContext(context.Background()); err != nil {
					ui.Error(fmt.Sprintf("Error waiting for server deletion: %s", err))
				}
			}
		}
	}

	if bootVolumeID != "" {
		ui.Say(fmt.Sprintf("Cleaning up boot volume %s...", bootVolumeID))
		if err := cli.DeleteVolume(
			context.Background(), s.ProjectID, s.Region, bootVolumeID,
		).Execute(); err != nil {
			ui.Error(fmt.Sprintf("Error deleting volume: %s", err))
		}
	}
}
