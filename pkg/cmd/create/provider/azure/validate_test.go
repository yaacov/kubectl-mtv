package azure

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "source",
		Namespace: "mtv",
		Secret:    "my-secret",
	}

	if err := validateProviderOptions(base); err != nil {
		t.Fatalf("validateProviderOptions() with secret error = %v, want nil", err)
	}

	withTenant := base
	withTenant.AzureTenantID = "tenant"
	if err := validateProviderOptions(withTenant); err == nil {
		t.Fatal("validateProviderOptions() with secret and tenant id error = nil, want error")
	}

	withResourceGroup := base
	withResourceGroup.AzureResourceGroup = "rg"
	if err := validateProviderOptions(withResourceGroup); err == nil {
		t.Fatal("validateProviderOptions() with secret and resource group error = nil, want error")
	}
}
