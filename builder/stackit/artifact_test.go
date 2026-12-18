package stackit

import (
	"testing"
)

func TestArtifact(t *testing.T) {
	artifact := &Artifact{
		StateData: map[string]interface{}{
			"image_id": "test-image-123",
		},
	}

	if artifact.BuilderId() != BuilderId {
		t.Fatalf("expected BuilderId %s, got %s", BuilderId, artifact.BuilderId())
	}

	if artifact.Id() != "test-image-123" {
		t.Fatalf("expected Id 'test-image-123', got '%s'", artifact.Id())
	}

	expectedStr := "A STACKIT image was created: test-image-123"
	if artifact.String() != expectedStr {
		t.Fatalf("expected String '%s', got '%s'", expectedStr, artifact.String())
	}

	if artifact.State("image_id") != "test-image-123" {
		t.Fatalf("expected State('image_id') == 'test-image-123'")
	}

	emptyArtifact := &Artifact{}
	if emptyArtifact.Id() != "" {
		t.Fatalf("expected empty Id for nil StateData, got '%s'", emptyArtifact.Id())
	}
	if emptyArtifact.String() != "No STACKIT image was created" {
		t.Fatalf("expected 'No STACKIT image was created', got '%s'", emptyArtifact.String())
	}
}
