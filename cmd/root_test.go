package cmd

import "testing"

func TestValidateOutputFormat(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		wantErr bool
	}{
		{name: "text", format: "text"},
		{name: "json", format: "json"},
		{name: "invalid", format: "yaml", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOutputFormat(tt.format)
			if tt.wantErr && err == nil {
				t.Fatalf("validateOutputFormat(%q) expected error", tt.format)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateOutputFormat(%q) unexpected error: %v", tt.format, err)
			}
		})
	}
}
