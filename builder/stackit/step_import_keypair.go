package stackit

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

type StepImportKeypair struct {
	Region      string
	KeypairName string
	Comm        *communicator.Config
}

func (s *StepImportKeypair) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepImportKeypair] ")

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		err := fmt.Errorf("missing %s in state", StateKeyServiceAccountKeyPath)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	pubKey, err := s.findPublicKey(state)
	if err != nil || pubKey == "" {
		err := fmt.Errorf("no SSH public key available for import: %w", err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	name := strings.TrimSpace(s.KeypairName)
	if name == "" {
		imageName, _ := state.Get(StateKeyImageName).(string)
		name = fmt.Sprintf("%s-keypair", imageName)
	}

	ui.Say(fmt.Sprintf("Importing stackit ssh keypair %q...", name))

	cli, cerr := iaas.NewAPIClient(config.WithServiceAccountKeyPath(serviceAccountKeyPath))
	if cerr != nil {
		err = fmt.Errorf("error creating IaaS API client: %w", cerr)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	payload := iaas.NewCreateKeyPairPayload(pubKey)
	payload.SetName(name)

	_, err = cli.
		CreateKeyPair(ctx).
		CreateKeyPairPayload(*payload).
		Execute()
	if err != nil {
		err = fmt.Errorf("error creating KeyPair (%s): %w", name, err)
		state.Put(StateKeyError, err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(StateKeyKeypairName, name)
	ui.Message(fmt.Sprintf("Keypair imported: %s", name))
	return multistep.ActionContinue
}

func (s *StepImportKeypair) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepImportKeypair] ")

	name, _ := state.Get(StateKeyKeypairName).(string)
	if name == "" {
		return
	}

	serviceAccountKeyPath, ok := state.Get(StateKeyServiceAccountKeyPath).(string)
	if !ok || serviceAccountKeyPath == "" {
		ui.Error(fmt.Sprintf("missing %s in state", StateKeyServiceAccountKeyPath))
		return
	}

	cli, err := iaas.NewAPIClient(config.WithServiceAccountKeyPath(serviceAccountKeyPath))
	if err != nil {
		ui.Error(fmt.Sprintf("Error creating client for cleanup: %s", err))
		return
	}

	ui.Say(fmt.Sprintf("Deleting keypair %s...", name))

	if err := cli.DeleteKeyPair(context.Background(), name).Execute(); err != nil {
		ui.Error(fmt.Sprintf("Error deleting keypair: %s", err))
		return
	}

	ui.Say("Keypair deleted.")
}

func (s *StepImportKeypair) findPublicKey(state multistep.StateBag) (string, error) {
	if s.Comm != nil && len(s.Comm.SSHPublicKey) > 0 {
		pk := strings.TrimSpace(string(s.Comm.SSHPublicKey))
		if pk != "" && strings.HasPrefix(pk, "ssh-") {
			return pk, nil
		}
	}

	if s.Comm != nil && len(s.Comm.SSHPrivateKey) > 0 {
		if signer, err := ssh.ParsePrivateKey(s.Comm.SSHPrivateKey); err == nil {
			pub := ssh.MarshalAuthorizedKey(signer.PublicKey())
			return strings.TrimSpace(string(pub)), nil
		}
	}

	if s.Comm != nil && s.Comm.SSHPrivateKeyFile != "" {
		if b, err := s.Comm.ReadSSHPrivateKeyFile(); err == nil {
			if signer, err := ssh.ParsePrivateKey(b); err == nil {
				pub := ssh.MarshalAuthorizedKey(signer.PublicKey())
				return strings.TrimSpace(string(pub)), nil
			}
		}
	}

	if v, ok := state.GetOk("ssh_key_public"); ok {
		if s, ok2 := v.(string); ok2 && strings.HasPrefix(strings.TrimSpace(s), "ssh-") {
			return strings.TrimSpace(s), nil
		}
	}

	return "", fmt.Errorf("no suitable public key found (communicator/state)")
}
