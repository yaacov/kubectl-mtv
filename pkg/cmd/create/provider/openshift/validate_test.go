package openshift

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "target",
		Namespace: "mtv",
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

	withInsecure := base
	withInsecure.InsecureSkipTLS = true
	if err := validateProviderOptions(withInsecure); err == nil {
		t.Fatal("validateProviderOptions() with secret and insecure skip TLS error = nil, want error")
	}
}
