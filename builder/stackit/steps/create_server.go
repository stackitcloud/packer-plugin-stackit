package steps

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/iaas"
)

type CreateServer struct {
	Service          iaas.IaaSService
	ServerName       string
	AvailabilityZone string
	MachineType      string
	ImageID          string
	BootVolumeSizeGB int64
	UserData         string
}

func (s *CreateServer) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	log := logger.Init(state, "[CreateServer] ")
	log.Say("Creating server...")

	var keypairName *string
	if value, ok := state.GetOk("keypair_name"); ok {
		if name, _ := value.(string); name != "" {
			keypairName = &name
			log.Message(fmt.Sprintf("Using keypair: %s", name))
		}
	}

	networkID, _ := state.Get("network_id").(string)
	if networkID == "" || len(networkID) < 36 {
		err := fmt.Errorf("network_id is empty or invalid")
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	options := iaas.CreateServerOpts{
		Name:                s.ServerName,
		AvailabilityZone:    s.AvailabilityZone,
		MachineType:         s.MachineType,
		NetworkID:           networkID,
		ImageID:             s.ImageID,
		BootVolumeSizeGB:    s.BootVolumeSizeGB,
		KeypairName:         keypairName,
		DeleteOnTermination: false,
	}

	securityGroupID, _ := state.Get("security_group_id").(string)
	if securityGroupID != "" {
		options.SecurityGroupID = securityGroupID
	}

	if s.UserData != "" {
		log.Message("Applying user_data...")
		options.UserData = s.UserData
	}

	server, err := s.Service.CreateServer(ctx, options)
	if err != nil {
		err = fmt.Errorf("error creating server: %w", err)
		state.Put("error", err)
		log.Error(err.Error())
		return multistep.ActionHalt
	}

	log.Message(fmt.Sprintf("Server created with ID: %s", server.ID))
	log.Message("Server is ready.")

	if server.BootVolumeID != "" {
		state.Put("boot_volume_id", server.BootVolumeID)
	}

	state.Put("server_id", server.ID)
	return multistep.ActionContinue
}

func (s *CreateServer) Cleanup(state multistep.StateBag) {
	log := logger.Init(state, "[CreateServer] ")

	serverID, _ := state.Get("server_id").(string)
	bootVolumeID, _ := state.Get("boot_volume_id").(string)

	if serverID == "" && bootVolumeID == "" {
		return
	}

	if serverID != "" {
		log.Say(fmt.Sprintf("Cleaning up server %s...", serverID))
		if err := s.Service.DeleteServer(context.Background(), serverID); err != nil {
			log.Error(fmt.Sprintf("Error deleting server: %s", err))
		}
	}

	if bootVolumeID != "" {
		log.Say(fmt.Sprintf("Cleaning up boot volume %s...", bootVolumeID))
		if err := s.Service.DeleteVolume(context.Background(), bootVolumeID); err != nil {
			log.Error(fmt.Sprintf("Error deleting volume: %s", err))
		}
	}
}
