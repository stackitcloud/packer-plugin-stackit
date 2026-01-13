package stackit

import (
	"context"
	"fmt"
	"reflect"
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
)

type StepCreateImage struct {
	ProjectID string
	Region    string
	Token     string

	ImageNamePrefix string

	VolumeReadyTimeout time.Duration
	VolumeReadyPoll    time.Duration

	ImageReadyTimeout time.Duration
	ImageReadyPoll    time.Duration
}

func (s *StepCreateImage) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreateImage] [Run] ")
	ui.Say("Creating image from boot volume …")

	bootVolID, _ := state.Get(stateKeyBootVolumeID).(string)
	if bootVolID == "" {
		err := fmt.Errorf("missing state key: %s", stateKeyBootVolumeID)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	cli, err := iaas.NewAPIClient(config.WithToken(s.Token))
	if err != nil {
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if s.VolumeReadyTimeout <= 0 {
		s.VolumeReadyTimeout = 10 * time.Minute
	}
	if s.VolumeReadyPoll <= 0 {
		s.VolumeReadyPoll = 5 * time.Second
	}
	if s.ImageReadyTimeout <= 0 {
		s.ImageReadyTimeout = 60 * time.Minute
	}
	if s.ImageReadyPoll <= 0 {
		s.ImageReadyPoll = 10 * time.Second
	}

	if err := waitForVolumeAvailable(
		ctx, ui, cli,
		s.ProjectID, s.Region, bootVolID,
		s.VolumeReadyTimeout, s.VolumeReadyPoll,
	); err != nil {
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	prefix := s.ImageNamePrefix
	if prefix == "" {
		prefix = "packer"
	}
	imageName := fmt.Sprintf("%s-%s", prefix, time.Now().UTC().Format("20060102T150405Z"))
	state.Put("image_name", imageName)

	payload := iaas.ImageFromVolumePayload{}
	setStringPtrField(&payload, []string{"Name", "ImageName"}, imageName)
	setStringPtrField(&payload, []string{"DiskFormat"}, "raw")
	setStringPtrField(&payload, []string{"ContainerFormat"}, "bare")

	ui.Message("Creating image status=queued")

	created, err := cli.
		ImageFromVolume(ctx, s.ProjectID, bootVolID, s.Region).
		ImageFromVolumePayload(payload).
		Execute()

	if err != nil {
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	if created == nil || created.Id == nil {
		err := fmt.Errorf("ImageFromVolume returned no image id")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	imageID := strings.TrimSpace(*created.Id)
	state.Put(stateKeyImageID, imageID)
	ui.Message("image_id: " + imageID)

	if err := waitForImageReady(
		ctx, ui, cli,
		s.ProjectID, s.Region, imageID,
		s.ImageReadyTimeout, s.ImageReadyPoll,
	); err != nil {
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	ui.Say("Image created")
	ui.Message("image_name: " + imageName)
	listAndPrintImages(ctx, ui, cli, s.ProjectID, s.Region, 20)
	return multistep.ActionContinue
}

func (s *StepCreateImage) Cleanup(state multistep.StateBag) {}

func waitForVolumeAvailable(
	ctx context.Context,
	ui interface{ Message(string) },
	cli *iaas.APIClient,
	projectID, region, volumeID string,
	timeout, poll time.Duration,
) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		vol, err := cli.GetVolume(ctx, projectID, region, volumeID).Execute()
		if err == nil && vol != nil && vol.Status != nil {
			ui.Message("boot volume status=" + *vol.Status)
			if *vol.Status == "AVAILABLE" {
				return nil
			}
			if *vol.Status == "ERROR" || *vol.Status == "DELETED" {
				return fmt.Errorf("volume in bad state: %s", *vol.Status)
			}
		}
		sleepOrCancel(ctx, poll)
	}
	return fmt.Errorf("timeout waiting for volume AVAILABLE")
}

func waitForImageReady(
	ctx context.Context,
	ui interface{ Message(string) },
	cli *iaas.APIClient,
	projectID, region, imageID string,
	timeout, poll time.Duration,
) error {
	imageID = strings.TrimSpace(imageID)

	ui.Message(fmt.Sprintf(
		"[DEBUG] GetImage(projectID=%q len=%d, region=%q len=%d, imageID=%q len=%d)",
		projectID, len(projectID),
		region, len(region),
		imageID, len(imageID),
	))

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		img, err := cli.GetImage(ctx, projectID, region, imageID).Execute()
		if err == nil && img != nil && img.Status != nil {
			ui.Message("image status=" + *img.Status)
			switch *img.Status {
			case "ACTIVE", "AVAILABLE", "READY":
				return nil
			case "ERROR", "FAILED":
				return fmt.Errorf("image failed (status=%s)", *img.Status)
			}
		}
		sleepOrCancel(ctx, poll)
	}
	return fmt.Errorf("timeout waiting for image READY")
}

func sleepOrCancel(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func setStringPtrField(dst any, fieldNames []string, value string) {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}

	for _, name := range fieldNames {
		f := v.FieldByName(name)
		if f.IsValid() && f.CanSet() && f.Kind() == reflect.Ptr {
			s := value
			f.Set(reflect.ValueOf(&s))
			return
		}
	}
}

func listAndPrintImages(
	ctx context.Context,
	ui interface{ Message(string) },
	cli *iaas.APIClient,
	projectID, region string,
	limit int,
) {
	if limit <= 0 {
		limit = 20
	}

	resp, err := cli.ListImages(ctx, projectID, region).Execute()
	if err != nil {
		ui.Message("[DEBUG] ListImages failed: " + err.Error())
		return
	}
	if resp == nil || resp.Items == nil {
		ui.Message("[DEBUG] ListImages: no items")
		return
	}

	items := *resp.Items
	if len(items) == 0 {
		ui.Message("[DEBUG] ListImages: empty")
		return
	}

	ui.Message(fmt.Sprintf("[DEBUG] Current images (showing up to %d):", limit))
	n := 0
	for _, it := range items {
		if n >= limit {
			break
		}

		id := ""
		name := ""
		status := ""

		if it.Id != nil {
			id = *it.Id
		}
		if it.Name != nil {
			name = *it.Name
		}
		if it.Status != nil {
			status = *it.Status
		}

		ui.Message(fmt.Sprintf("  - id=%s name=%q status=%s", id, name, status))
		n++
	}
}
