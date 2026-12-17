package iaas

import "testing"

func TestFormatCIDR(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "0.0.0.0/0"},
		{"0.0.0.0", "0.0.0.0/0"},
		{"0.0.0.0/0", "0.0.0.0/0"},
		{"192.168.1.100", "192.168.1.100/32"},
		{"10.0.0.0/24", "10.0.0.0/24"},
		{"  1.2.3.4  ", "1.2.3.4/32"},
		{"  0.0.0.0  ", "0.0.0.0/0"},
	}

	for _, tt := range tests {
		actual := formatCIDR(tt.input)
		if actual != tt.expected {
			t.Errorf("formatCIDR(%q) = %q; want %q", tt.input, actual, tt.expected)
		}
	}
}
