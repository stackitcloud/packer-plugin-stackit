package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type CreatePublicIP struct {
	Service iaas.IaaSService
}

func (s *CreatePublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[CreatePublicIP] ")
	log.Say("Creating Public IP...")

	publicIP, err := s.Service.CreatePublicIP(ctx)
	if err != nil {
		err = fmt.Errorf("error creating Public IP: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put("public_ip_id", publicIP.ID)
	log.Message(fmt.Sprintf("Public IP ID: %s", publicIP.ID))

	if publicIP.IP != "" {
		state.Put("public_ip", publicIP.IP)
		log.Message(fmt.Sprintf("Public IP Address: %s", publicIP.IP))
	}

	return multistep.ActionContinue
}

func (s *CreatePublicIP) Cleanup(state multistep.StateBag) {
	log := logger.Init(state, "[CreatePublicIP] ")

	publicIPID, _ := state.Get("public_ip_id").(string)
	if publicIPID == "" {
		return
	}

	log.Say(fmt.Sprintf("Deleting Public IP %s...", publicIPID))

	if err := s.Service.DeletePublicIP(context.Background(), publicIPID); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "resource not found") {
			log.Error(fmt.Sprintf("Error deleting Public IP: %s", err))
		} else {
			log.Message("Public IP already deleted (not found).")
		}
		return
	}

	log.Say("Public IP deleted.")
}
