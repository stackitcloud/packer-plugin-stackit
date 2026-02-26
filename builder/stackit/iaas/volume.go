package iaas

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/stackitcloud/stackit-sdk-go/core/runtime"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

func (s *stackitService) DeleteVolume(ctx context.Context, volumeID string) error {
	var httpResp *http.Response
	ctxWithResp := runtime.WithCaptureHTTPResponse(ctx, &httpResp)

	if err := s.client.DeleteVolume(ctxWithResp, s.projectID, s.region, volumeID).Execute(); err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("error deleting volume: %w", err)
	}

	if httpResp != nil {
		if reqID := httpResp.Header.Get(wait.XRequestIDHeader); reqID != "" {
			// Wait for deletion if needed
			if _, err := wait.ProjectRequestWaitHandler(ctx, s.client, s.projectID, s.region, reqID).
				WaitWithContext(ctx); err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "404") || strings.Contains(strings.ToLower(err.Error()), "not found") {
					return nil
				}
				return fmt.Errorf("error waiting for volume deletion: %w", err)
			}
		}
	}
	return nil
}

func (s *stackitService) WaitForVolume(ctx context.Context, volumeID string) error {
	deadline := time.Now().Add(10 * time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for volume AVAILABLE")
		}

		vol, err := s.client.GetVolume(ctx, s.projectID, s.region, volumeID).Execute()
		if err == nil && vol != nil && vol.Status != nil {
			status := strings.TrimSpace(*vol.Status)
			switch status {
			case "AVAILABLE":
				return nil
			case "ERROR", "DELETED":
				return fmt.Errorf("volume in bad state: %s", status)
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
