package vsphere

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "source",
		Namespace: "mtv",
		URL:       "https://vcenter/sdk",
		Secret:    "my-secret",
	}

	if err := validateProviderOptions(base); err != nil {
		t.Fatalf("validateProviderOptions() with secret error = %v, want nil", err)
	}

	withUsername := base
	withUsername.Username = "admin"
	if err := validateProviderOptions(withUsername); err == nil {
		t.Fatal("validateProviderOptions() with secret and username error = nil, want error")
	}

	withCACert := base
	withCACert.CACert = "cert"
	if err := validateProviderOptions(withCACert); err == nil {
		t.Fatal("validateProviderOptions() with secret and cacert error = nil, want error")
	}

	withInsecure := base
	withInsecure.InsecureSkipTLS = true
	if err := validateProviderOptions(withInsecure); err == nil {
		t.Fatal("validateProviderOptions() with secret and insecure skip TLS error = nil, want error")
	}
}

func TestCreateProviderSecretNamespace(t *testing.T) {
	tests := []struct {
		name          string
		secret        string
		wantName      string
		wantNamespace string
	}{
		{
			name:          "name only uses provider namespace",
			secret:        "vsphere-creds",
			wantName:      "vsphere-creds",
			wantNamespace: "mtv",
		},
		{
			name:          "namespace prefix overrides provider namespace",
			secret:        "secrets/vsphere-creds",
			wantName:      "vsphere-creds",
			wantNamespace: "secrets",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, _, err := CreateProvider(nil, providerutil.ProviderOptions{
				Name:      "source",
				Namespace: "mtv",
				URL:       "https://vcenter/sdk",
				Secret:    tt.secret,
				DryRun:    true,
			})
			if err != nil {
				t.Fatalf("CreateProvider() error = %v", err)
			}
			if provider.Spec.Secret.Name != tt.wantName || provider.Spec.Secret.Namespace != tt.wantNamespace {
				t.Fatalf("Spec.Secret = %s/%s, want %s/%s",
					provider.Spec.Secret.Namespace, provider.Spec.Secret.Name, tt.wantNamespace, tt.wantName)
			}
		})
	}
}
