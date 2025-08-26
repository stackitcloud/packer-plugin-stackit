// builder/stackit/step_snapshot_volume.go
package stackit

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/core/utils"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas/wait"
)

type StepSnapshotVolume struct {
	ProjectID    string
	Region       string
	Token        string
	SnapshotName string
}

func (s *StepSnapshotVolume) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)

	cli, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		state.Put("error", fmt.Errorf("iaas client: %w", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	volID, _ := state.Get("boot_volume_id").(string)
	serverID, _ := state.Get("server_id").(string)
	if volID == "" {
		if serverID == "" {
			err := fmt.Errorf("no boot_volume_id or server_id in state")
			state.Put("error", err)
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
		srv, err := cli.GetServer(ctx, s.ProjectID, serverID).Execute()
		if err != nil || srv.BootVolume == nil || srv.BootVolume.Id == nil {
			if err == nil {
				err = fmt.Errorf("server has no boot volume info")
			}
			state.Put("error", fmt.Errorf("GetServer: %w", err))
			ui.Error(err.Error())
			return multistep.ActionHalt
		}
		volID = *srv.BootVolume.Id
		state.Put("boot_volume_id", volID)
	}

	before, _ := cli.ListSnapshots(ctx, s.ProjectID).Execute()
	if before != nil && before.Items != nil {
		ui.Say(fmt.Sprintf("snapshots BEFORE: %d", len(*before.Items)))
		for _, it := range *before.Items {
			var id, name string
			if it.Id != nil {
				id = *it.Id
			}
			if it.Name != nil {
				name = *it.Name
			}
			ui.Message(fmt.Sprintf(" - %s  (%s)", name, id))
		}
	}

	ui.Say("Creating volume snapshot…")
	payload := iaas.CreateSnapshotPayload{
		Name:     utils.Ptr(s.SnapshotName),
		VolumeId: utils.Ptr(volID),
	}
	snap, err := cli.CreateSnapshot(ctx, s.ProjectID).CreateSnapshotPayload(payload).Execute()
	if err != nil {
		state.Put("error", fmt.Errorf("CreateSnapshot: %w", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if snap.Id == nil {
		err := fmt.Errorf("CreateSnapshot returned nil id")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	snap, err = wait.CreateSnapshotWaitHandler(ctx, cli, s.ProjectID, *snap.Id).WaitWithContext(ctx)
	if err != nil {
		state.Put("error", fmt.Errorf("wait snapshot: %w", err))
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	after, _ := cli.ListSnapshots(ctx, s.ProjectID).Execute()
	if after != nil && after.Items != nil {
		ui.Say(fmt.Sprintf("snapshots AFTER: %d", len(*after.Items)))
		for _, it := range *after.Items {
			var id, name string
			if it.Id != nil {
				id = *it.Id
			}
			if it.Name != nil {
				name = *it.Name
			}
			ui.Message(fmt.Sprintf(" - %s  (%s)", name, id))
		}
	}

	state.Put("snapshot_id", *snap.Id)
	ui.Say(fmt.Sprintf("snapshot created: %s", *snap.Id))
	return multistep.ActionContinue
}

func (s *StepSnapshotVolume) Cleanup(state multistep.StateBag) {}
