package iaas

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/models"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	iaasAPI "github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

func (s *stackitService) CreateServer(ctx context.Context, opts CreateServerOpts) (*models.Server, error) {
	payload := iaasAPI.CreateServerPayload{
		Name:             utils.Ptr(opts.Name),
		AvailabilityZone: utils.Ptr(opts.AvailabilityZone),
		MachineType:      utils.Ptr(opts.MachineType),
		Networking: &iaasAPI.CreateServerPayloadGetNetworkingArgType{
			CreateServerNetworking: &iaasAPI.CreateServerNetworking{
				NetworkId: utils.Ptr(opts.NetworkID),
			},
		},
		BootVolume: &iaasAPI.CreateServerPayloadGetBootVolumeArgType{
			Size:                utils.Ptr(opts.BootVolumeSizeGB),
			DeleteOnTermination: utils.Ptr(opts.DeleteOnTermination),
			Source: &iaasAPI.BootVolumeSource{
				Id:   utils.Ptr(opts.ImageID),
				Type: utils.Ptr("image"),
			},
		},
		KeypairName: opts.KeypairName,
	}

	if opts.UserData != "" {
		userDataBytes := []byte(opts.UserData)
		payload.UserData = &userDataBytes
	}

	if opts.SecurityGroupID != "" {
		payload.SecurityGroups = &[]string{opts.SecurityGroupID}
	}

	server, err := s.client.CreateServer(ctx, s.projectID, s.region).
		CreateServerPayload(payload).Execute()
	if err != nil {
		return nil, fmt.Errorf("error creating server: %w", err)
	}
	if server == nil || server.Id == nil || strings.TrimSpace(*server.Id) == "" {
		return nil, fmt.Errorf("server creation returned nil or empty ID")
	}

	serverID := *server.Id

	// Wait for server to be ready
	srv, err := wait.CreateServerWaitHandler(ctx, s.client, s.projectID, s.region, serverID).WaitWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("error waiting for server creation: %w", err)
	}

	bootVolumeID := ""
	if srv.BootVolume != nil && srv.BootVolume.Id != nil {
		bootVolumeID = *srv.BootVolume.Id
	}

	return &models.Server{
		ID:           serverID,
		BootVolumeID: bootVolumeID,
	}, nil
}

func (s *stackitService) DeleteServer(ctx context.Context, serverID string) error {
	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := s.client.DeleteServer(ctxWithResp, s.projectID, s.region, serverID).Execute(); err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("error deleting server: %w", err)
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(ctx, s.client, s.projectID, s.region, reqID).
				WaitWithContext(ctx); err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "404") || strings.Contains(strings.ToLower(err.Error()), "not found") {
					return nil
				}
				return fmt.Errorf("error waiting for server deletion: %w", err)
			}
		}
	}

	return nil
}

func (s *stackitService) StopServer(ctx context.Context, serverID string) error {
	if err := s.client.StopServer(ctx, s.projectID, s.region, serverID).Execute(); err != nil {
		return fmt.Errorf("error stopping server: %w", err)
	}

	if _, err := wait.StopServerWaitHandler(ctx, s.client, s.projectID, s.region, serverID).WaitWithContext(ctx); err != nil {
		return fmt.Errorf("error waiting for server stop: %w", err)
	}

	return nil
}
