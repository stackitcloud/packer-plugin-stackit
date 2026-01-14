package stackit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

const (
	stateKeyBootVolumeID = "boot_volume_id"
	stateKeyImageID      = "image_id"
	stateKeyImageName    = "image_name"

	imageNamePrefix = "packer"

	volumeReadyTimeout = 10 * time.Minute
	volumeReadyPoll    = 5 * time.Second

	imageReadyTimeout = 60 * time.Minute
	imageReadyPoll    = 10 * time.Second

	diskFormat = "raw"
)

type StepCreateImage struct {
	ProjectID string
	Region    string
	Token     string
	ImageName string
}

func (s *StepCreateImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreateImage] ")
	ui.Say("Creating image from boot volume …")

	bootVolID, _ := state.Get(stateKeyBootVolumeID).(string)
	bootVolID = strings.TrimSpace(bootVolID)
	if bootVolID == "" {
		return halt(state, ui, fmt.Errorf("missing state key: %s", stateKeyBootVolumeID))
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		return halt(state, ui, err)
	}

	if err := waitForVolumeAvailable(
		ctx, cli,
		s.ProjectID, s.Region, bootVolID,
		volumeReadyTimeout, volumeReadyPoll,
	); err != nil {
		return halt(state, ui, err)
	}

	imageName := s.ImageName
	if imageName == "" {
		imageName = fmt.Sprintf("%s-%s", imageNamePrefix, time.Now().UTC().Format("20060102T150405Z"))
	}
	state.Put(stateKeyImageName, imageName)

	payload := iaas.ImageFromVolumePayload{
		Name:       &imageName,
		DiskFormat: ptr(diskFormat),
	}

	ui.Message("Creating image (queued)")

	created, err := cli.
		ImageFromVolume(ctx, s.ProjectID, bootVolID, s.Region).
		ImageFromVolumePayload(payload).
		Execute()
	if err != nil {
		return halt(state, ui, err)
	}

	if created == nil || created.Id == nil || strings.TrimSpace(*created.Id) == "" {
		return halt(state, ui, fmt.Errorf("ImageFromVolume returned no image id"))
	}

	imageID := strings.TrimSpace(*created.Id)
	state.Put(stateKeyImageID, imageID)
	ui.Message("image_id: " + imageID)

	if err := waitForImageReady(
		ctx, cli,
		s.ProjectID, s.Region, imageID,
		imageReadyTimeout, imageReadyPoll,
	); err != nil {
		return halt(state, ui, err)
	}

	ui.Say("Image created")
	ui.Message("image_name: " + imageName)
	return multistep.ActionContinue
}

func (s *StepCreateImage) Cleanup(state multistep.StateBag) {}

func halt(state multistep.StateBag, ui interface{ Error(string) }, err error) multistep.StepAction {
	state.Put("error", err)
	ui.Error(err.Error())
	return multistep.ActionHalt
}

func waitForVolumeAvailable(
	ctx context.Context,
	cli *iaas.APIClient,
	projectID, region, volumeID string,
	timeout, poll time.Duration,
) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(poll)
	defer ticker.Stop()

	var lastStatus string

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for volume AVAILABLE")
		}

		vol, err := cli.GetVolume(ctx, projectID, region, volumeID).Execute()
		if err == nil && vol != nil && vol.Status != nil {
			status := strings.TrimSpace(*vol.Status)
			if status != "" && status != lastStatus {
				lastStatus = status
			}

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

func waitForImageReady(
	ctx context.Context,
	cli *iaas.APIClient,
	projectID, region, imageID string,
	timeout, poll time.Duration,
) error {
	imageID = strings.TrimSpace(imageID)
	if imageID == "" {
		return fmt.Errorf("missing imageID")
	}

	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(poll)
	defer ticker.Stop()

	var lastStatus string

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for image READY")
		}

		img, err := cli.GetImage(ctx, projectID, region, imageID).Execute()
		if err == nil && img != nil && img.Status != nil {
			status := strings.TrimSpace(*img.Status)
			if status != "" && status != lastStatus {
				lastStatus = status
			}

			switch status {
			case "ACTIVE", "AVAILABLE", "READY":
				return nil
			case "ERROR", "FAILED":
				return fmt.Errorf("image failed (status=%s)", status)
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func ptr[T any](v T) *T { return &v }
