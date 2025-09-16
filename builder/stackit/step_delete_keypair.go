package stackit

import (
	"context"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

type StepDeleteKeypair struct {
	Region string
	Token  string
}

func (s *StepDeleteKeypair) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packer.Ui)
	name, _ := state.Get(stateKeyKeypairName).(string)
	if name == "" {
		ui.Message("[cleanup] delete-keypair: nothing to do (no keypair name)")
		return multistep.ActionContinue
	}

	cli, err := iaas.NewAPIClient(config.WithRegion(s.Region), config.WithToken(s.Token))
	if err != nil {
		ui.Message("[cleanup] delete-keypair: cannot create client: " + err.Error())
		return multistep.ActionContinue
	}

	ui.Say("Deleting keypair " + name + " …")

	if err := cli.DeleteKeyPair(ctx, name).Execute(); err != nil {
		ui.Message("[cleanup] delete-keypair: " + err.Error())
		return multistep.ActionContinue
	}

	ui.Say("Keypair deleted.")
	return multistep.ActionContinue
}

func (s *StepDeleteKeypair) Cleanup(state multistep.StateBag) {}
