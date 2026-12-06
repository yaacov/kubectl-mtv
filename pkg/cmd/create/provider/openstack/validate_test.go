package openstack

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "source",
		Namespace: "mtv",
		URL:       "https://keystone/v3",
		Secret:    "my-secret",
	}

	if err := validateProviderOptions(base); err != nil {
		t.Fatalf("validateProviderOptions() with secret error = %v, want nil", err)
	}

	withToken := base
	withToken.Token = "token"
	if err := validateProviderOptions(withToken); err == nil {
		t.Fatal("validateProviderOptions() with secret and token error = nil, want error")
	}

	withDomain := base
	withDomain.DomainName = "Default"
	if err := validateProviderOptions(withDomain); err == nil {
		t.Fatal("validateProviderOptions() with secret and domain error = nil, want error")
	}
}
