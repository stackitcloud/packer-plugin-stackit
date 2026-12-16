package iaas

import (
	"context"

	"github.com/stackitcloud/packer-plugin-stackit/builder/stackit/models"
)

type CreateServerOpts struct {
	Name                string
	AvailabilityZone    string
	MachineType         string
	NetworkID           string
	ImageID             string
	BootVolumeSizeGB    int64
	SecurityGroupID     string
	KeypairName         *string
	DeleteOnTermination bool
	UserData            string
}

type IaaSService interface {
	// Server
	CreateServer(ctx context.Context, options CreateServerOpts) (*models.Server, error)
	DeleteServer(ctx context.Context, serverID string) error
	StopServer(ctx context.Context, serverID string) error

	// Network
	CreateNetwork(ctx context.Context, name string) (*models.Network, error)
	DeleteNetwork(ctx context.Context, networkID string) error

	// Security Group
	CreateSecurityGroup(ctx context.Context, name string) (*models.SecurityGroup, error)
	AddSecurityGroupRuleSSH(ctx context.Context, securityGroupID, ipAddress string) error
	AddSecurityGroupRuleICMP(ctx context.Context, securityGroupID, ipAddress string) error
	DeleteSecurityGroup(ctx context.Context, securityGroupID string) error

	// Image
	CreateImage(ctx context.Context, name string, bootVolumeID string, labels map[string]string) (*models.Image, error)
	GetImage(ctx context.Context, imageID string) (*models.Image, error)

	// Public IP
	CreatePublicIP(ctx context.Context) (*models.PublicIP, error)
	DeletePublicIP(ctx context.Context, ipID string) error
	AttachPublicIP(ctx context.Context, publicIPID, serverID string) (*models.PublicIP, *models.ServerNIC, error)

	// Keypair
	ImportKeypair(ctx context.Context, name, publicKey string) (*models.Keypair, error)
	DeleteKeypair(ctx context.Context, name string) error

	// Volume
	DeleteVolume(ctx context.Context, volumeID string) error
	WaitForVolume(ctx context.Context, volumeID string) error
}
