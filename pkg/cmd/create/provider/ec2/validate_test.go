package ec2

import (
	"testing"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/create/provider/providerutil"
)

func TestValidateProviderOptionsSecret(t *testing.T) {
	base := providerutil.ProviderOptions{
		Name:      "source",
		Namespace: "mtv",
		EC2Region: "us-east-1",
		Secret:    "my-secret",
	}

	if err := validateProviderOptions(base); err != nil {
		t.Fatalf("validateProviderOptions() with secret error = %v, want nil", err)
	}

	withUsername := base
	withUsername.Username = "AKIA"
	if err := validateProviderOptions(withUsername); err == nil {
		t.Fatal("validateProviderOptions() with secret and username error = nil, want error")
	}

	withTargetKey := base
	withTargetKey.EC2TargetAccessKeyID = "AKIA-TARGET"
	if err := validateProviderOptions(withTargetKey); err == nil {
		t.Fatal("validateProviderOptions() with secret and target access key error = nil, want error")
	}
}
