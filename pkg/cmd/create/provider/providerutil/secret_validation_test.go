package providerutil

import (
	"strings"
	"testing"
)

func TestValidateNoSecretBackedFields(t *testing.T) {
	tests := []struct {
		name    string
		secret  string
		fields  []SecretBackedField
		wantErr string
	}{
		{
			name:   "no secret allows credential flags",
			secret: "",
			fields: []SecretBackedField{StringField("--username", "user")},
		},
		{
			name:   "secret allows no credential flags",
			secret: "my-secret",
			fields: []SecretBackedField{StringField("--username", ""), BoolField("--insecure", false)},
		},
		{
			name:    "secret rejects string flag",
			secret:  "my-secret",
			fields:  []SecretBackedField{StringField("--username", "user")},
			wantErr: "--username",
		},
		{
			name:    "secret rejects bool flag",
			secret:  "my-secret",
			fields:  []SecretBackedField{BoolField("--provider-insecure-skip-tls", true)},
			wantErr: "--provider-insecure-skip-tls",
		},
		{
			name:   "secret rejects all provided flags in one message",
			secret: "my-secret",
			fields: []SecretBackedField{
				StringField("--username", "user"),
				StringField("--password", "pass"),
			},
			wantErr: "--username, --password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNoSecretBackedFields(tt.secret, tt.fields...)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateNoSecretBackedFields() error = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateNoSecretBackedFields() error = nil, want containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("ValidateNoSecretBackedFields() error = %q, want containing %q", err.Error(), tt.wantErr)
			}
		})
	}
}
