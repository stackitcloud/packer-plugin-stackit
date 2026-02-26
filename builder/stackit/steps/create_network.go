package steps

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type CreateNetwork struct {
	Service  iaas.IaaSService
	ConfigID string
}

func (s *CreateNetwork) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[CreateNetwork] ")
	log.Say("Configuring Network...")

	if s.ConfigID != "" {
		log.Message(fmt.Sprintf("Using provided Network ID: %s", s.ConfigID))
		state.Put("network_id", s.ConfigID)
		return multistep.ActionContinue
	}

	log.Message("No Network ID provided. Creating a temporary one...")
	imageName, _ := state.Get("image_name").(string)
	networkName := fmt.Sprintf("%s-network", imageName)

	network, err := s.Service.CreateNetwork(ctx, networkName)
	if err != nil {
		err = fmt.Errorf("error creating network: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	log.Message(fmt.Sprintf("Network created with ID: %s", network.ID))
	state.Put("network_id", network.ID)
	log.Message("Network is ready.")

	return multistep.ActionContinue
}

func (s *CreateNetwork) Cleanup(state multistep.StateBag) {
	log := logger.Init(state, "[CreateNetwork] ")

	if s.ConfigID != "" {
		return // Do not delete user-provided network
	}

	networkID, _ := state.Get("network_id").(string)
	if networkID == "" {
		return
	}

	log.Say(fmt.Sprintf("Cleaning up Network %s...", networkID))
	if err := s.Service.DeleteNetwork(context.Background(), networkID); err != nil {
		log.Error(fmt.Sprintf("Error deleting network: %s", err))
		return
	}
	log.Message("Network deleted.")
}
