package providerutil

import "testing"

func TestParseSecretRef(t *testing.T) {
	tests := []struct {
		name             string
		secret           string
		defaultNamespace string
		wantName         string
		wantNamespace    string
	}{
		{
			name:             "name only uses default namespace",
			secret:           "my-secret",
			defaultNamespace: "mtv",
			wantName:         "my-secret",
			wantNamespace:    "mtv",
		},
		{
			name:             "namespace and name are split",
			secret:           "secrets/my-secret",
			defaultNamespace: "mtv",
			wantName:         "my-secret",
			wantNamespace:    "secrets",
		},
		{
			name:             "only first separator is used",
			secret:           "secrets/team/my-secret",
			defaultNamespace: "mtv",
			wantName:         "team/my-secret",
			wantNamespace:    "secrets",
		},
		{
			name:             "empty secret uses default namespace",
			secret:           "",
			defaultNamespace: "mtv",
			wantName:         "",
			wantNamespace:    "mtv",
		},
		{
			name:             "trailing slash is not a namespace separator",
			secret:           "my-secret/",
			defaultNamespace: "mtv",
			wantName:         "my-secret/",
			wantNamespace:    "mtv",
		},
		{
			name:             "leading slash is not a namespace separator",
			secret:           "/my-secret",
			defaultNamespace: "mtv",
			wantName:         "/my-secret",
			wantNamespace:    "mtv",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, namespace := ParseSecretRef(tt.secret, tt.defaultNamespace)
			if name != tt.wantName || namespace != tt.wantNamespace {
				t.Fatalf("ParseSecretRef(%q, %q) = (%q, %q), want (%q, %q)",
					tt.secret, tt.defaultNamespace, name, namespace, tt.wantName, tt.wantNamespace)
			}
		})
	}
}
