package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type CreateImage struct {
	Service     iaas.IaaSService
	ImageName   string
	BaseImageID string
	Labels      map[string]string
}

func (s *CreateImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[CreateImage] ")
	log.Say("Creating image from boot volume...")

	bootVolumeID, _ := state.Get("boot_volume_id").(string)
	bootVolumeID = strings.TrimSpace(bootVolumeID)
	if bootVolumeID == "" {
		err := fmt.Errorf("missing state key: %s", "boot_volume_id")
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	if err := s.Service.WaitForVolume(ctx, bootVolumeID); err != nil {
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	log.Message("Creating image (queued)")

	// Build labels: start with base image labels, then apply user-provided overrides.
	// We fetch the base image labels here to ensure the new image inherits all metadata
	// (like OS versions or custom properties) from the source image.
	labels := map[string]string{}

	if s.BaseImageID != "" {
		baseImage, err := s.Service.GetImage(ctx, s.BaseImageID)
		if err != nil {
			log.Message(fmt.Sprintf("Warning: could not read base image labels: %s", err))
		} else if baseImage != nil && baseImage.Labels != nil {
			for key, value := range baseImage.Labels {
				if strVal, ok := value.(string); ok {
					labels[key] = strVal
				} else {
					labels[key] = fmt.Sprintf("%v", value)
				}
			}
			log.Message(fmt.Sprintf("Copied %d label(s) from base image", len(labels)))
		}
	}

	for key, value := range s.Labels {
		labels[key] = value
	}

	image, err := s.Service.CreateImage(ctx, s.ImageName, bootVolumeID, labels)
	if err != nil {
		err = fmt.Errorf("error creating image: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	// Store the final image ID in the state bag so it can be picked up by post-processors
	// or documented in the Packer manifest.
	state.Put("image_id", image.ID)
	log.Message(fmt.Sprintf("Image ID: %s", image.ID))
	log.Say("Image created")
	log.Message(fmt.Sprintf("Image Name: %s", image.Name))

	if len(image.Labels) > 0 {
		log.Message("Image details:")
		log.Message(fmt.Sprintf("  ID:     %s", image.ID))
		log.Message(fmt.Sprintf("  Name:   %s", image.Name))
		log.Message("  Labels:")
		for key, value := range image.Labels {
			log.Message(fmt.Sprintf("    %s = %v", key, value))
		}
	}

	return multistep.ActionContinue
}

func (s *CreateImage) Cleanup(state multistep.StateBag) {}
