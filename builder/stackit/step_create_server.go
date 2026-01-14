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
	Token            string
	ServerName       string
	AvailabilityZone string
	MachineType      string
	ImageID          string
	BootVolumeSizeGB int64
	NetworkID        string
	SecurityGroupID  string
}

const (
	stateKeyServerID         = "server_id"
	stateKeyPrimaryNICID     = "primary_nic_id"
	stateKeyPrimaryNetworkID = "primary_network_id"
	stateKeyPublicIPAddr     = "public_ip"
	stateKeyPrivateIPAddr    = "private_ip"
)

func (s *StepCreateServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreateServer] [Run] ")
	ui.Say("Creating server…")

	iaasClient, err := iaas.NewAPIClient(
		config.WithToken(s.Token),
	)
	if err != nil {
		err = fmt.Errorf("[IaaS API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	var keypairName *string
	if v, ok := state.GetOk(stateKeyKeypairName); ok {
		if n, _ := v.(string); n != "" {
			keypairName = &n
			ui.Message("using keypair: " + n)
		}
	}

	if s.NetworkID == "" || len(s.NetworkID) < 36 {
		err := fmt.Errorf("network_id is empty/invalid. Please use a valid Network ID")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	payload := iaas.CreateServerPayload{
		Name:             utils.Ptr(s.ServerName),
		AvailabilityZone: utils.Ptr(s.AvailabilityZone),
		MachineType:      utils.Ptr(s.MachineType),
		Networking: &iaas.CreateServerPayloadGetNetworkingArgType{
			CreateServerNetworking: &iaas.CreateServerNetworking{
				NetworkId: utils.Ptr(s.NetworkID),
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

	if s.SecurityGroupID != "" {
		sg := []string{s.SecurityGroupID}
		payload.SecurityGroups = &sg
	}

	server, err := iaasClient.CreateServer(ctx, s.ProjectID, s.Region).
		CreateServerPayload(payload).Execute()
	if err != nil {
		err = fmt.Errorf("[IaaS API] Create server: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if server == nil || server.Id == nil || *server.Id == "" {
		err = fmt.Errorf("[IaaS API] Create server returned nil/empty ID")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	ui.Message(fmt.Sprintf("server id: %s", *server.Id))

	server, err = wait.CreateServerWaitHandler(ctx, iaasClient, s.ProjectID, s.Region, *server.Id).WaitWithContext(ctx)
	if err != nil {
		err = fmt.Errorf("[IaaS API] wait create: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if server.BootVolume != nil && server.BootVolume.Id != nil {
		state.Put("boot_volume_id", *server.BootVolume.Id)
	}

	state.Put("server_id", *server.Id)
	ui.Say("Server created and ready")
	return multistep.ActionContinue
}

func (s *StepCreateServer) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepCreateServer] [Cleanup] ")

	serverID, _ := state.Get(stateKeyServerID).(string)
	bootVolumeID, _ := state.Get(stateKeyBootVolumeID).(string)

	if serverID == "" && bootVolumeID == "" {
		ui.Message("Nothing to do")
		return
	}

	cli, err := iaas.NewAPIClient(
		config.WithToken(s.Token),
	)
	if err != nil {
		ui.Message("Cannot create client: " + err.Error())
		return
	}

	if serverID != "" {
		ui.Say("Deleting server " + serverID + " …")

		var httpResp *http.Response
		ctxWithResp := runtime.WithCaptureHTTPResponse(context.Background(), &httpResp)

		if err := cli.DeleteServer(ctxWithResp, s.ProjectID, s.Region, serverID).Execute(); err != nil {
			ui.Message("create-server: " + err.Error())
		} else if httpResp != nil {
			if reqID := firstHeader(httpResp.Header, wait.XRequestIDHeader); reqID != "" {
				if _, err := wait.ProjectRequestWaitHandler(
					context.Background(), cli, s.ProjectID, s.Region, reqID,
				).WaitWithContext(context.Background()); err != nil {
					ui.Message("create-server wait: " + err.Error())
				}
			}
		}
	}

	if bootVolumeID != "" {
		ui.Say("Deleting boot volume " + bootVolumeID + " …")
		if err := cli.DeleteVolume(
			context.Background(), s.ProjectID, s.Region, bootVolumeID,
		).Execute(); err != nil {
			ui.Message("delete-volume: " + err.Error())
		}
	}

	ui.Say("Cleanup finished.")
}
