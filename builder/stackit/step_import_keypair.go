package stackit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep"

	"github.com/stackitcloud/packer-plugin-stackit/builder/logger"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

const (
	stateKeyKeypairName               = "stackit_keypair_name"
	stateKeyCommunicatorPublicKey     = "communicator_public_key"
	stateKeyCommunicatorPrivatePEM    = "communicator_private_key_pem"
	stateKeyCommunicatorPrivateSigner = "communicator_private_key"
)

type StepImportKeypair struct {
	Region      string
	Token       string
	KeypairName string
	Labels      map[string]interface{}
	Comm        *communicator.Config
}

func (s *StepImportKeypair) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := logger.Init(state, "[StepImportKeypair] [Run] ")

	pubKey, err := s.findPublicKey(state)
	if err != nil || pubKey == "" {
		ui.Error(fmt.Sprintf("no SSH public key available for import: %v", err))
		state.Put("error", fmt.Errorf("no ssh public key available for import"))
		return multistep.ActionHalt
	}

	name := strings.TrimSpace(s.KeypairName)
	if name == "" {
		name = fmt.Sprintf("packer-%d", time.Now().UnixNano())
	}

	ui.Say(fmt.Sprintf("Importing stackit ssh keypair %q …", name))

	cli, cerr := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if cerr != nil {
		err = fmt.Errorf("[IaaS API] Creating client: %w", cerr)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	payload := iaas.NewCreateKeyPairPayload(pubKey)
	payload.SetName(name)
	if s.Labels != nil {
		payload.SetLabels(s.Labels)
	}

	_, err = cli.
		CreateKeyPair(ctx).
		CreateKeyPairPayload(*payload).
		Execute()
	if err != nil {
		err = fmt.Errorf("[Iaas API] Create KeyPair(%s): %w", name, err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(stateKeyKeypairName, name)
	ui.Message(fmt.Sprintf("Keypair imported: %s", name))
	return multistep.ActionContinue
}

func (s *StepImportKeypair) Cleanup(state multistep.StateBag) {
	ui := logger.Init(state, "[StepImportKeypair] [Cleanup] ")

	name, _ := state.Get(stateKeyKeypairName).(string)
	if name == "" {
		ui.Message("import-keypair: nothing to do - no keypair name")
		return
	}

	cli, err := iaas.NewAPIClient(
		config.WithRegion(s.Region),
		config.WithToken(s.Token),
	)
	if err != nil {
		ui.Message("import-keypair: cannot create client: " + err.Error())
		return
	}

	ui.Say("Deleting keypair " + name + " …")

	if err := cli.DeleteKeyPair(context.Background(), name).Execute(); err != nil {
		ui.Message("import-keypair: " + err.Error())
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
