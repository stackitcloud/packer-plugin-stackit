package stackit

import (
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

func newIaaSClient(token string, projectID string) (*iaas.APIClient, error) {
	cfg := config.WithToken(token)
	client, err := iaas.NewAPIClient(cfg)
	if err != nil {
		return nil, err
	}
	return client, nil
}
