package stackit

import (
	"testing"
)

func TestBuilder_Prepare_MissingRequired(t *testing.T) {
	b := &Builder{}
	_, _, err := b.Prepare(map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error when required fields are missing, got nil")
	}
}

func TestBuilder_Prepare_EnvVars(t *testing.T) {
	t.Setenv("STACKIT_SERVICE_ACCOUNT_KEY_PATH", "/tmp/sa-key.json")
	t.Setenv("STACKIT_PROJECT_ID", "p-12345")
	t.Setenv("STACKIT_REGION", "eu02")
	t.Setenv("STACKIT_AVAILABILITY_ZONE", "eu02-1")
	t.Setenv("STACKIT_ENDPOINT", "https://api-qa.stackit.cloud")

	b := &Builder{}
	_, _, err := b.Prepare(map[string]interface{}{
		"image_id": "img-999",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if b.config.ServiceAccountKeyPath != "/tmp/sa-key.json" {
		t.Errorf("expected ServiceAccountKeyPath /tmp/sa-key.json, got %s", b.config.ServiceAccountKeyPath)
	}
	if b.config.ProjectID != "p-12345" {
		t.Errorf("expected ProjectID p-12345, got %s", b.config.ProjectID)
	}
	if b.config.Region != "eu02" {
		t.Errorf("expected Region eu02, got %s", b.config.Region)
	}
	if b.config.AvailabilityZone != "eu02-1" {
		t.Errorf("expected AvailabilityZone eu02-1, got %s", b.config.AvailabilityZone)
	}
	if b.config.Endpoint != "https://api-qa.stackit.cloud" {
		t.Errorf("expected Endpoint https://api-qa.stackit.cloud, got %s", b.config.Endpoint)
	}
	if b.config.MachineType != "g1.1" {
		t.Errorf("expected default MachineType g1.1, got %s", b.config.MachineType)
	}
	if b.config.BootVolumeSizeGB != 4 {
		t.Errorf("expected default BootVolumeSizeGB 4, got %d", b.config.BootVolumeSizeGB)
	}
	if b.config.Comm.SSHUsername != "ubuntu" {
		t.Errorf("expected default SSHUsername ubuntu, got %s", b.config.Comm.SSHUsername)
	}
	if b.config.Comm.SSHPort != 22 {
		t.Errorf("expected Comm.Prepare to default SSHPort to 22, got %d", b.config.Comm.SSHPort)
	}
}

func TestBuilder_Prepare_InvalidCommunicator(t *testing.T) {
	b := &Builder{}
	_, _, err := b.Prepare(map[string]interface{}{
		"service_account_key_path": "/tmp/key.json",
		"project_id":               "p-123",
		"image_id":                 "img-123",
		"communicator":             "invalid-type",
	})
	if err == nil {
		t.Fatal("expected error for invalid communicator type, got nil")
	}
}
