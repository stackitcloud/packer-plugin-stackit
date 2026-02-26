package steps

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type AttachPublicIP struct {
	Service iaas.IaaSService
}

func (s *AttachPublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[AttachPublicIP] ")
	log.Say("Attaching Public IP to Server...")

	serverID, _ := state.Get("server_id").(string)
	if serverID == "" {
		err := fmt.Errorf("server_id is empty")
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	publicIPID, _ := state.Get("public_ip_id").(string)
	if publicIPID == "" {
		err := fmt.Errorf("public_ip_id is empty")
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	publicIP, networkInterface, err := s.Service.AttachPublicIP(ctx, publicIPID, serverID)
	if err != nil {
		err = fmt.Errorf("error attaching Public IP: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	if networkInterface != nil {
		if networkInterface.IPv4 != "" {
			state.Put("private_ip", networkInterface.IPv4)
			log.Message(fmt.Sprintf("Private IP Address: %s", networkInterface.IPv4))
		}
	}

	if publicIP != nil && publicIP.IP != "" {
		state.Put("public_ip", publicIP.IP)
		log.Message(fmt.Sprintf("Public IP Address: %s", publicIP.IP))
	}

	return multistep.ActionContinue
}

func (s *AttachPublicIP) Cleanup(state multistep.StateBag) {
}
