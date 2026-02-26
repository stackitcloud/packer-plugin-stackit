package iaas

import (
	"fmt"

	"github.com/stackitcloud/stackit-sdk-go/core/config"
	iaasAPI "github.com/stackitcloud/stackit-sdk-go/services/iaas"
)

type stackitService struct {
	client    *iaasAPI.APIClient
	projectID string
	region    string
}

func NewStackitService(keyPath, projectID, region, endpoint string) (IaaSService, error) {
	var client *iaasAPI.APIClient
	var err error

	if endpoint != "" {
		client, err = iaasAPI.NewAPIClient(
			config.WithServiceAccountKeyPath(keyPath),
			config.WithEndpoint(endpoint),
		)
	} else {
		client, err = iaasAPI.NewAPIClient(
			config.WithServiceAccountKeyPath(keyPath),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("error creating IaaS API client: %w", err)
	}

	return &stackitService{
		client:    client,
		projectID: projectID,
		region:    region,
	}, nil
}
