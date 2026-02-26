package iaas

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/models"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	iaasAPI "github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

func (s *stackitService) CreateImage(ctx context.Context, name string, bootVolumeID string, labels map[string]string) (*models.Image, error) {
	payload := iaasAPI.ImageFromVolumePayload{
		Name:       &name,
		DiskFormat: utils.Ptr("raw"),
	}

	created, err := s.client.
		ImageFromVolume(ctx, s.projectID, bootVolumeID, s.region).
		ImageFromVolumePayload(payload).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("error creating image: %w", err)
	}

	if created == nil || created.Id == nil || strings.TrimSpace(*created.Id) == "" {
		return nil, fmt.Errorf("ImageFromVolume returned no image id")
	}

	imageID := strings.TrimSpace(*created.Id)

	if err := s.waitForImageReady(ctx, imageID); err != nil {
		return nil, fmt.Errorf("error waiting for image readiness: %v", err)
	}

	resultLabels := make(map[string]interface{})

	if len(labels) > 0 {
		updatePayload := iaasAPI.NewUpdateImagePayload()

		// Combine explicit labels provided by the user.
		// These labels were merged with base image labels in the step layer.
		userInterfaceLabels := make(map[string]interface{})
		for key, value := range labels {
			userInterfaceLabels[key] = value
			resultLabels[key] = value
		}

		if len(userInterfaceLabels) > 0 {
			updatePayload.SetLabels(userInterfaceLabels)
		}

		// Update the newly created image with the combined labels.
		_, err = s.client.UpdateImage(ctx, s.projectID, s.region, imageID).
			UpdateImagePayload(*updatePayload).
			Execute()
		if err != nil {
			return nil, fmt.Errorf("error updating image labels: %v", err)
		}
	}

	return &models.Image{
		ID:     imageID,
		Name:   name,
		Labels: resultLabels,
	}, nil
}

func (s *stackitService) GetImage(ctx context.Context, imageID string) (*models.Image, error) {
	image, err := s.client.GetImage(ctx, s.projectID, s.region, imageID).Execute()
	if err != nil {
		return nil, err
	}

	m := &models.Image{}
	if image.Id != nil {
		m.ID = *image.Id
	}
	if image.Name != nil {
		m.Name = *image.Name
	}
	if image.HasLabels() {
		m.Labels = *image.Labels
	}
	return m, nil
}

// waitForImageReady polls the IaaS API until the image reaches a terminal READY state.
// It times out after 60 minutes.
func (s *stackitService) waitForImageReady(ctx context.Context, imageID string) error {
	deadline := time.Now().Add(60 * time.Minute)
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for image READY")
		}

		image, err := s.client.GetImage(ctx, s.projectID, s.region, imageID).Execute()
		if err == nil && image != nil && image.Status != nil {
			status := strings.TrimSpace(*image.Status)
			fmt.Printf("DEBUG: Image %s status is: %s\n", imageID, status)

			// Map various READY statuses from different providers or SDK versions
			switch strings.ToUpper(status) {
			case "READY", "ACTIVE", "AVAILABLE", "OK":
				return nil
			case "ERROR", "DELETED", "DELETING", "FAILED":
				return fmt.Errorf("image in bad state: %s", status)
			}
		} else {
			if err != nil {
				fmt.Printf("DEBUG: Error getting image %s: %v\n", imageID, err)
			} else {
				fmt.Printf("DEBUG: Image %s no status returned\n", imageID)
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
