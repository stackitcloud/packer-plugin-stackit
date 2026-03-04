package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type ImportKeypair struct {
	Service    iaas.IaaSService
	ConfigName string
	Comm       *communicator.Config

	keyName string
}

func (s *ImportKeypair) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[ImportKeypair] ")
	log.Say("Configuring Keypair...")

	if s.ConfigName != "" { // Key pair name supplied by user
		log.Message("Using provided keypair...")
		log.Message(fmt.Sprintf("Name: %s", s.ConfigName))
		state.Put("keypair_name", s.ConfigName)
		return multistep.ActionContinue
	}

	if len(s.Comm.SSHPublicKey) == 0 {
		err := fmt.Errorf("no SSH public key available and no keypair name provided")
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	log.Message("Importing temporary keypair...")

	imageName, _ := state.Get("image_name").(string)
	s.keyName = imageName + "-keypair"

	keypair, err := s.Service.ImportKeypair(ctx, s.keyName, string(s.Comm.SSHPublicKey))
	if err != nil {
		err = fmt.Errorf("error importing keypair (%s): %w", s.keyName, err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put("keypair_name", keypair.Name)
	log.Message(fmt.Sprintf("Keypair Name: %s", keypair.Name))

	return multistep.ActionContinue
}

func (s *ImportKeypair) Cleanup(state multistep.StateBag) {
	log := logger.Init(state, "[ImportKeypair] ")

	if s.ConfigName != "" { // Was supplied by user, meaning it was not generated or imported here
		return
	}

	keyName := state.Get("keypair_name")
	if keyName == nil || keyName == "" { // Nothing to delete
		return
	}

	keyPairName, ok := keyName.(string)
	if !ok {
		log.Error(fmt.Sprintf("Keypair Name %v is not a string", keyName))
		return
	}

	if strings.TrimSpace(keyPairName) == "" { // Nothing to delete
		return
	}

	log.Say(fmt.Sprintf("Deleting Keypair %s...", keyPairName))

	if err := s.Service.DeleteKeypair(context.Background(), keyPairName); err != nil {
		log.Error(fmt.Sprintf("Error deleting keypair: %s", err))
		return
	}

	log.Message("Keypair deleted.")
}
