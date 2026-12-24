package settings

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/cli-runtime/pkg/genericclioptions"

	"github.com/yaacov/kubectl-mtv/pkg/cmd/settings"
)

// settingNameCompletions completes ForkliftController setting names from the
// cluster schema. Returns no completions when the cluster cannot be reached
// (e.g. completion outside a cluster context).
func settingNameCompletions(kubeConfigFlags *genericclioptions.ConfigFlags, toComplete string) ([]string, cobra.ShellCompDirective) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if catalog, err := settings.ResolveCatalog(ctx, kubeConfigFlags); err == nil {
		var completions []string
		for _, name := range catalog.Names(true) {
			if strings.HasPrefix(name, toComplete) {
				completions = append(completions, name)
			}
		}
		sort.Strings(completions)
		return completions, cobra.ShellCompDirectiveNoFileComp
	}

	return nil, cobra.ShellCompDirectiveNoFileComp
}

// resolveCatalogForCompletion resolves the settings catalog, returning nil
// when it cannot be reached. The lookup is bounded by a 5s timeout under the
// given parent context, so it respects the caller's cancellation/deadline.
func resolveCatalogForCompletion(parent context.Context, kubeConfigFlags *genericclioptions.ConfigFlags) *settings.Catalog {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	catalog, err := settings.ResolveCatalog(ctx, kubeConfigFlags)
	if err != nil {
		return nil
	}
	return catalog
}
