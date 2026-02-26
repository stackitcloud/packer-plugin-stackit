package iaas

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/models"
	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	iaasAPI "github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

func (s *stackitService) CreatePublicIP(ctx context.Context) (*models.PublicIP, error) {
	req := s.client.CreatePublicIP(ctx, s.projectID, s.region)
	payload := iaasAPI.CreatePublicIPPayload{}
	req = req.CreatePublicIPPayload(payload)

	ip, err := req.Execute()
	if err != nil {
		return nil, fmt.Errorf("error creating Public IP: %w", err)
	}
	if ip == nil || ip.Id == nil || *ip.Id == "" {
		return nil, fmt.Errorf("CreatePublicIP returned no ID")
	}

	res := &models.PublicIP{ID: *ip.Id}
	if ip.Ip != nil && *ip.Ip != "" {
		res.IP = *ip.Ip
	}

	return res, nil
}

func (s *stackitService) DeletePublicIP(ctx context.Context, ipID string) error {
	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := s.client.DeletePublicIP(ctxWithResp, s.projectID, s.region, ipID).Execute(); err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("error deleting Public IP: %w", err)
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
		if _, err := wait.ProjectRequestWaitHandler(ctx, s.client, s.projectID, s.region, reqID).
			WaitWithContext(ctx); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "404") || strings.Contains(strings.ToLower(err.Error()), "not found") {
				return nil
			}
			return fmt.Errorf("error waiting for Public IP deletion: %w", err)
		}
	}

	return nil
}

func (s *stackitService) AttachPublicIP(ctx context.Context, publicIPID, serverID string) (*models.PublicIP, *models.ServerNIC, error) {
	nicList, lerr := s.client.ListServerNICs(ctx, s.projectID, s.region, serverID).Execute()
	if lerr != nil {
		return nil, nil, fmt.Errorf("error listing server NICs: %w", lerr)
	}

	if nicList == nil || nicList.Items == nil || len(*nicList.Items) == 0 {
		return nil, nil, fmt.Errorf("server %s has no NICs according to ListServerNics; aborting attach", serverID)
	}

	nics := *nicList.Items
	primary := nics[0]

	serverNic := &models.ServerNIC{}
	if primary.Id != nil {
		serverNic.ID = *primary.Id
	}
	if primary.NetworkId != nil {
		serverNic.NetworkID = *primary.NetworkId
	}
	if primary.Ipv4 != nil {
		serverNic.IPv4 = *primary.Ipv4
	}

	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := s.client.AddPublicIpToServer(ctxWithResp, s.projectID, s.region, serverID, publicIPID).Execute(); err != nil {
		return nil, nil, fmt.Errorf("error attaching public IP: %w", err)
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(ctx, s.client, s.projectID, s.region, reqID).
				WaitWithContext(ctx); err != nil {
				return nil, nil, fmt.Errorf("error waiting for public IP attachment: %w", err)
			}
		}
	}

	pip, perr := s.client.GetPublicIP(ctx, s.projectID, s.region, publicIPID).Execute()
	publicIP := &models.PublicIP{ID: publicIPID}

	if perr == nil && pip != nil {
		if pip.Ip != nil && *pip.Ip != "" {
			publicIP.IP = *pip.Ip
		}
	}

	return publicIP, serverNic, nil
}
