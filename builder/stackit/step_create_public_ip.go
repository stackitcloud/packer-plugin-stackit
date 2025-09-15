package stackit

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

const stateKeyPublicIPID = "public_ip_id"

type StepCreatePublicIP struct {
	ProjectID string
	Region    string
	Token     string
}

func (s *StepCreatePublicIP) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)
	ui.Say("Creating STACKIT Public IP …")

	cli, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		err = fmt.Errorf("[iaas API] creating client: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	req := cli.CreatePublicIP(ctx, s.ProjectID)
	payload := iaas.CreatePublicIPPayload{}
	req = req.CreatePublicIPPayload(payload)

	ip, err := req.Execute()
	if err != nil {
		err = fmt.Errorf("[iaas API] CreatePublicIP: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}
	if ip == nil || ip.Id == nil || *ip.Id == "" {
		err = fmt.Errorf("[iaas API] CreatePublicIP returned no ID")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(stateKeyPublicIPID, *ip.Id)
	ui.Message("public ip id: " + *ip.Id)

	if ip.Ip != nil && *ip.Ip != "" {
		state.Put("public_ip", *ip.Ip)
		ui.Message("public ip: " + *ip.Ip)
	}

	return multistep.ActionContinue
}

func (s *StepCreatePublicIP) Cleanup(state multistep.StateBag) {
}
