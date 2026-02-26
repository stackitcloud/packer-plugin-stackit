package models

type Server struct {
	ID           string
	BootVolumeID string
}

type Network struct {
	ID string
}

type SecurityGroup struct {
	ID string
}

type PublicIP struct {
	ID string
	IP string
}

type Image struct {
	ID     string
	Name   string
	Labels map[string]interface{}
}

type Keypair struct {
	Name string
}

// ServerNIC represents a network interface attached to a server, used during public IP attachment.
type ServerNIC struct {
	ID        string
	NetworkID string
	IPv4      string
}
