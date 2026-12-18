package steps

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type CreateSecurityGroup struct {
	Service         iaas.IaaSService
	ConfigID        string
	SecurityGroupID string
}

func (s *CreateSecurityGroup) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[CreateSecurityGroup] ")
	log.Say("Configuring Security Group...")

	if s.ConfigID != "" {
		log.Message(fmt.Sprintf("Using provided Security Group ID: %s", s.ConfigID))
		s.SecurityGroupID = s.ConfigID
		state.Put("security_group_id", s.ConfigID)
		return multistep.ActionContinue
	}

	imageName, _ := state.Get("image_name").(string)
	securityGroupName := imageName + "-sg"

	log.Message(fmt.Sprintf("No Security Group ID provided. Creating a temporary one: %s", securityGroupName))

	securityGroup, err := s.Service.CreateSecurityGroup(ctx, securityGroupName)
	if err != nil {
		err = fmt.Errorf("error creating security group: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	securityGroupID := securityGroup.ID
	s.SecurityGroupID = securityGroupID
	state.Put("security_group_id", securityGroupID)
	log.Message(fmt.Sprintf("Security Group created with ID: %s", securityGroupID))

	publicIPAddress, err := s.getPublicIP()
	if err != nil {
		log.Message("Warning: could not get public IP; adding SSH rule for 0.0.0.0/0")
		publicIPAddress = "0.0.0.0/0"
	} else {
		log.Message(fmt.Sprintf("Adding SSH rule for IP %s", publicIPAddress))
	}

	// Add SSH Rule
	if err := s.Service.AddSecurityGroupRuleSSH(ctx, securityGroupID, publicIPAddress); err != nil {
		err = fmt.Errorf("error adding SSH rule: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}
	log.Message("Successfully added SSH rule.")

	// Add ICMP Rule
	if err := s.Service.AddSecurityGroupRuleICMP(ctx, securityGroupID, publicIPAddress); err != nil {
		err = fmt.Errorf("error adding ICMP rule: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}
	log.Message("Successfully added ICMP rule.")

	log.Message("Security Group is ready.")
	return multistep.ActionContinue
}

func (s *CreateSecurityGroup) Cleanup(state multistep.StateBag) {
	log := logger.Init(state, "[CreateSecurityGroup] ")

	if s.ConfigID != "" {
		return // Do not delete user-provided security group
	}

	if s.SecurityGroupID == "" {
		return
	}

	log.Say(fmt.Sprintf("Cleaning up Security Group %s...", s.SecurityGroupID))
	if err := s.Service.DeleteSecurityGroup(context.Background(), s.SecurityGroupID); err != nil {
		log.Error(fmt.Sprintf("Error deleting security group: %s", err))
		return
	}
	log.Say("Security Group deleted.")
}

func (s *CreateSecurityGroup) getPublicIP() (string, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	response, err := client.Get("https://api.ipify.org")
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(body)), nil
}
