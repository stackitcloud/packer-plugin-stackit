package logger

import (
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

// prefUi wraps packer.Ui and prepends a static prefix to all messages.
type prefUi struct {
	packer.Ui // embed to satisfy any future methods automatically
	prefix    string
}

// --- Prefixed overrides ---
func (p *prefUi) Ask(s string) (string, error) {
	return p.Ui.Ask(p.prefix + s)
}

// Some packer versions define Askf; implement it too.
func (p *prefUi) Askf(format string, args ...interface{}) (string, error) {
	return p.Ui.Askf(p.prefix+format, args...)
}

func (p *prefUi) Message(s string) { p.Ui.Message(p.prefix + s) }
func (p *prefUi) Say(s string)     { p.Ui.Say(p.prefix + s) }
func (p *prefUi) Error(s string)   { p.Ui.Error(p.prefix + s) }

// Init returns a prefixed UI using the base UI from state.
// Use it as a drop-in replacement for: ui := state.Get("ui").(packer.Ui)
func Init(state multistep.StateBag, prefix string) packer.Ui {
	base := state.Get("ui").(packer.Ui)
	return &prefUi{Ui: base, prefix: prefix}
}
