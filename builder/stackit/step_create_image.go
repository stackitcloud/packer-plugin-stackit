package stackit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

const (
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
	ui.Say("Creating image from boot volume...")

	bootVolID, _ := state.Get(StateKeyBootVolumeID).(string)
	bootVolID = strings.TrimSpace(bootVolID)
	if bootVolID == "" {
		err := fmt.Errorf("missing state key: %s", StateKeyBootVolumeID)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		err = fmt.Errorf("error creating IaaS API client: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if err := waitForVolumeAvailable(
		ctx, cli,
		s.ProjectID, s.Region, bootVolID,
		volumeReadyTimeout, volumeReadyPoll,
	); err != nil {
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	imageName := s.ImageName
	if imageName == "" {
		imageName = fmt.Sprintf("%s-%s", imageNamePrefix, time.Now().UTC().Format("20060102T150405Z"))
	}
	state.Put(StateKeyImageName, imageName)

	payload := iaas.ImageFromVolumePayload{
		Name:       &imageName,
		DiskFormat: utils.Ptr(diskFormat),
	}

	ui.Message("Creating image (queued)")

	created, err := cli.
		ImageFromVolume(ctx, s.ProjectID, bootVolID, s.Region).
		ImageFromVolumePayload(payload).
		Execute()
	if err != nil {
		err = fmt.Errorf("error creating image: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if created == nil || created.Id == nil || strings.TrimSpace(*created.Id) == "" {
		err = fmt.Errorf("ImageFromVolume returned no image id")
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	imageID := strings.TrimSpace(*created.Id)
	state.Put(StateKeyImageID, imageID)
	ui.Message(fmt.Sprintf("Image ID: %s", imageID))

	if err := waitForImageReady(
		ctx, cli,
		s.ProjectID, s.Region, imageID,
		imageReadyTimeout, imageReadyPoll,
	); err != nil {
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Image created")
	ui.Message(fmt.Sprintf("Image Name: %s", imageName))
	return multistep.ActionContinue
}

func (s *StepCreateImage) Cleanup(state multistep.StateBag) {}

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
