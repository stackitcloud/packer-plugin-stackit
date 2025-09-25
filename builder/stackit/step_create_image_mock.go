package stackit

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
)

type StepCreateImageMock struct{}

func (s *StepCreateImageMock) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepCreateImage] [Mock] [Run] ")

	ui.Say("Creating image")

	// TODO: Add api call for image creation
	imageID := fakeImageID()

	ui.Message("Creating image status=queued")
	sleepOrCancel(ctx, 800*time.Millisecond)

	ui.Say("Image created")
	ui.Message(fmt.Sprintf("final image_id=%s", imageID))
	state.Put("image_id", imageID)

	return multistep.ActionContinue
}

func (s *StepCreateImageMock) Cleanup(state multistep.StateBag) {
}

func fakeImageID() string {
	ts := time.Now().UTC().Format("20060102T150405Z")
	return fmt.Sprintf("img-os-%s-%06d", ts, time.Now().Nanosecond()%1000000)
}

func sleepOrCancel(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return
	case <-t.C:
		return
	}
}
