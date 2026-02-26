package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type StopServer struct {
	Service iaas.IaaSService
}

func (s *StopServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[StopServer] ")
	log.Say("Stopping server...")

	serverID, _ := state.Get("server_id").(string)
	serverID = strings.TrimSpace(serverID)
	if serverID == "" {
		err := fmt.Errorf("missing state key: %s", "server_id")
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	if err := s.Service.StopServer(ctx, serverID); err != nil {
		err = fmt.Errorf("error stopping Server: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	log.Message(fmt.Sprintf("Server stopped: %s", serverID))

	return multistep.ActionContinue
}

func (s *StopServer) Cleanup(state multistep.StateBag) {}
