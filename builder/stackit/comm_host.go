package stackit

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func CommHostFromState() func(multistep.StateBag) (string, error) {
	return func(state multistep.StateBag) (string, error) {
		if v, ok := state.GetOk("public_ip"); ok {
			if ip, _ := v.(string); ip != "" {
				return ip, nil
			}
		}
		if v, ok := state.GetOk("private_ip"); ok {
			if ip, _ := v.(string); ip != "" {
				return ip, nil
			}
		}
		return "", fmt.Errorf("no SSH host in state (public_ip/private_ip)")
	}
}

func ctxFrom(state multistep.StateBag) context.Context {
	if v, ok := state.GetOk("context"); ok {
		if c, ok := v.(context.Context); ok {
			return c
		}
	}
	return context.Background()
}
