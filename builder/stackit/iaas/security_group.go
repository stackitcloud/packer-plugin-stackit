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

func (s *stackitService) CreateSecurityGroup(ctx context.Context, name string) (*models.SecurityGroup, error) {
	payload := iaasAPI.CreateSecurityGroupPayload{
		Name:        utils.Ptr(name),
		Description: utils.Ptr("Temporary security group for Packer build"),
	}

	sg, err := s.client.CreateSecurityGroup(ctx, s.projectID, s.region).
		CreateSecurityGroupPayload(payload).Execute()
	if err != nil {
		return nil, fmt.Errorf("error creating security group: %w", err)
	}
	if sg == nil || sg.Id == nil {
		return nil, fmt.Errorf("security group creation returned nil or no ID")
	}

	return &models.SecurityGroup{ID: *sg.Id}, nil
}

func formatCIDR(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" || ip == "0.0.0.0" || ip == "0.0.0.0/0" {
		return "0.0.0.0/0"
	}
	if strings.Contains(ip, "/") {
		return ip
	}
	return ip + "/32"
}

func (s *stackitService) AddSecurityGroupRuleSSH(ctx context.Context, sgID, ip string) error {
	sshRule := iaasAPI.CreateSecurityGroupRulePayload{
		Direction: utils.Ptr("ingress"),
		Ethertype: utils.Ptr("IPv4"),
		Protocol: &iaasAPI.CreateProtocol{
			String: utils.Ptr("tcp"),
		},
		PortRange: &iaasAPI.PortRange{
			Min: utils.Ptr(int64(22)),
			Max: utils.Ptr(int64(22)),
		},
		IpRange: utils.Ptr(formatCIDR(ip)),
	}
	_, err := s.client.CreateSecurityGroupRule(ctx, s.projectID, s.region, sgID).
		CreateSecurityGroupRulePayload(sshRule).Execute()
	if err != nil {
		return fmt.Errorf("error creating SSH rule: %w", err)
	}
	return nil
}

func (s *stackitService) AddSecurityGroupRuleICMP(ctx context.Context, sgID, ip string) error {
	icmpRule := iaasAPI.CreateSecurityGroupRulePayload{
		Direction: utils.Ptr("ingress"),
		Ethertype: utils.Ptr("IPv4"),
		Protocol: &iaasAPI.CreateProtocol{
			String: utils.Ptr("icmp"),
		},
		IpRange: utils.Ptr(formatCIDR(ip)),
	}
	_, err := s.client.CreateSecurityGroupRule(ctx, s.projectID, s.region, sgID).
		CreateSecurityGroupRulePayload(icmpRule).Execute()
	if err != nil {
		return fmt.Errorf("error creating ICMP rule: %w", err)
	}
	return nil
}

func (s *stackitService) DeleteSecurityGroup(ctx context.Context, sgID string) error {
	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := s.client.DeleteSecurityGroup(ctxWithResp, s.projectID, s.region, sgID).Execute(); err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("error deleting security group: %w", err)
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			if _, err := wait.ProjectRequestWaitHandler(ctx, s.client, s.projectID, s.region, reqID).
				WaitWithContext(ctx); err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "404") || strings.Contains(strings.ToLower(err.Error()), "not found") {
					return nil
				}
				return fmt.Errorf("error waiting for security group deletion: %w", err)
			}
		}
	}
	return nil
}
