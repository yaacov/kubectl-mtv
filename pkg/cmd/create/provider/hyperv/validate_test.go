package hyperv

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "source",
		Namespace: "mtv",
		URL:       "https://hyperv",
		Secret:    "my-secret",
	}

	if err := validateProviderOptions(base); err != nil {
		t.Fatalf("validateProviderOptions() with secret error = %v, want nil", err)
	}

	withSMBUrl := base
	withSMBUrl.SMBUrl = "//hyperv/share"
	if err := validateProviderOptions(withSMBUrl); err == nil {
		t.Fatal("validateProviderOptions() with secret and smb-url error = nil, want error")
	}

	withUsername := base
	withUsername.Username = "Administrator"
	if err := validateProviderOptions(withUsername); err == nil {
		t.Fatal("validateProviderOptions() with secret and username error = nil, want error")
	}
}
