package generic

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "source",
		Namespace: "mtv",
		URL:       "https://ovirt/ovirt-engine/api",
		Secret:    "my-secret",
	}

	if err := validateProviderOptions(base, "ovirt"); err != nil {
		t.Fatalf("validateProviderOptions() with secret error = %v, want nil", err)
	}

	withUsername := base
	withUsername.Username = "admin@internal"
	if err := validateProviderOptions(withUsername, "ovirt"); err == nil {
		t.Fatal("validateProviderOptions() with secret and username error = nil, want error")
	}

	withToken := base
	withToken.Token = "token"
	if err := validateProviderOptions(withToken, "ovirt"); err == nil {
		t.Fatal("validateProviderOptions() with secret and token error = nil, want error")
	}
}
