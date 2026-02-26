package iaas

import (
	"context"
	"fmt"
	"strings"

	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/models"
	iaasAPI "github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

func (s *stackitService) ImportKeypair(ctx context.Context, name, publicKey string) (*models.Keypair, error) {
	payload := iaasAPI.NewCreateKeyPairPayload(publicKey)
	payload.SetName(name)

	_, err := s.client.CreateKeyPair(ctx).
		CreateKeyPairPayload(*payload).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("error creating KeyPair (%s): %w", name, err)
	}

	return &models.Keypair{Name: name}, nil
}

func (s *stackitService) DeleteKeypair(ctx context.Context, name string) error {
	if err := s.client.DeleteKeyPair(ctx, name).Execute(); err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(strings.ToLower(err.Error()), "not found") {
			return nil
		}
		return fmt.Errorf("error deleting keypair: %w", err)
	}
	return nil
}
