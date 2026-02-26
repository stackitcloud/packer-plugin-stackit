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

func (s *stackitService) CreateNetwork(ctx context.Context, name string) (*models.Network, error) {
	payload := iaasAPI.CreateNetworkPayload{
		Name: utils.Ptr(name),
		Ipv4: &iaasAPI.CreateNetworkIPv4{
			CreateNetworkIPv4WithPrefixLength: &iaasAPI.CreateNetworkIPv4WithPrefixLength{
				PrefixLength: utils.Ptr(int64(24)),
			},
		},
	}

	network, err := s.client.CreateNetwork(ctx, s.projectID, s.region).
		CreateNetworkPayload(payload).Execute()
	if err != nil {
		return nil, fmt.Errorf("error creating network: %w", err)
	}
	if network == nil || network.Id == nil {
		return nil, fmt.Errorf("network creation returned nil or no ID")
	}

	networkID := *network.Id

	_, err = wait.CreateNetworkWaitHandler(ctx, s.client, s.projectID, s.region, networkID).WaitWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("error waiting for network creation: %w", err)
	}

	return &models.Network{ID: networkID}, nil
}

func (s *stackitService) DeleteNetwork(ctx context.Context, networkID string) error {
	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := s.client.DeleteNetwork(ctxWithResp, s.projectID, s.region, networkID).Execute(); err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("error deleting network: %w", err)
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(ctx, s.client, s.projectID, s.region, reqID).
				WaitWithContext(ctx); err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "404") || strings.Contains(strings.ToLower(err.Error()), "not found") {
					return nil
				}
				return fmt.Errorf("error waiting for network deletion: %w", err)
			}
		}
	}

	return nil
}
