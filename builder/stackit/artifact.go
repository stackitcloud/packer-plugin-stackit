package stackit

import "fmt"

type Artifact struct {
	StateData map[string]interface{}
}

func (*Artifact) BuilderId() string {
	return BuilderId
}

func (a *Artifact) Files() []string {
	return []string{}
}

func (a *Artifact) Id() string {
	if a.StateData != nil {
		if imageID, ok := a.StateData["image_id"].(string); ok {
			return imageID
		}
	}
	return ""
}

func (a *Artifact) String() string {
	if id := a.Id(); id != "" {
		return fmt.Sprintf("A STACKIT image was created: %s", id)
	}
	return "No STACKIT image was created"
}

func (a *Artifact) State(name string) interface{} {
	if a.StateData == nil {
		return nil
	}
	return a.StateData[name]
}

func (a *Artifact) Destroy() error {
	return nil
}
