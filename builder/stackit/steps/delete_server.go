package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type DeleteServer struct {
	Service iaas.IaaSService
}

func (s *DeleteServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[DeleteServer] ")
	log.Say("Deleting server...")

	serverID, _ := state.Get("server_id").(string)
	serverID = strings.TrimSpace(serverID)
	if serverID == "" {
		log.Message("Skipping server deletion, no server created.")
		return multistep.ActionContinue
	}

	if err := s.Service.DeleteServer(ctx, serverID); err != nil {
		err = fmt.Errorf("error deleting Server: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}
	state.Put("server_id", "")
	log.Message("Server deleted.")

	return multistep.ActionContinue
}

func (s *DeleteServer) Cleanup(state multistep.StateBag) {}
