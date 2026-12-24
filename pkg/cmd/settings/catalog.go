// Package settings — dynamic discovery of the ForkliftController schema.
//
// Instead of shipping a hardcoded snapshot of ForkliftController settings,
// the available fields are discovered at runtime from the cluster: the
// ForkliftController CRD is read and its OpenAPI v3 schema for spec is
// translated into SettingDefinition values (names, types, defaults, enums,
// descriptions).
//
// The CRD is the single source of truth. Two small hand-maintained lists
// exist in the binary, both visibility/display niceties only:
//
//   - categoryByName — best-effort display category grouping; unknown fields
//     get CategoryUnclassified. The category also drives visibility: the
//     default (non-`--all`) view shows only settings in the feature category
//     (the operator's feature flags); everything else is hidden and only
//     shown with --all.
//
// There is no embedded fallback catalog: if discovery fails, commands return
// an error.
package settings

import (
	"context"
	"fmt"
	"sort"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/klog/v2"

	"github.com/yaacov/kubectl-mtv/pkg/util/client"
)

const forkliftControllerCRDName = "forkliftcontrollers.forklift.konveyor.io"

// Catalog is the runtime-discovered set of ForkliftController settings.
// Build it with ResolveCatalog.
type Catalog struct {
	// all contains every setting present in the cluster schema, keyed by name.
	all map[string]SettingDefinition
}

// ResolveCatalog discovers the ForkliftController schema from the cluster by
// reading the ForkliftController CRD. Returns an error if the schema cannot
// be discovered.
func ResolveCatalog(ctx context.Context, configFlags *genericclioptions.ConfigFlags) (*Catalog, error) {
	dynamicClient, err := client.GetDynamicClient(configFlags)
	if err != nil {
		return nil, wrapClusterError(err, "failed to create Kubernetes client")
	}

	crd, err := dynamicClient.Resource(client.CustomResourceDefinitionsGVR).Get(ctx, forkliftControllerCRDName, metav1.GetOptions{})
	if err != nil {
		return nil, wrapClusterError(err, "failed to read the ForkliftController CRD (cannot discover available settings)")
	}

	return BuildCatalog(crd)
}

// BuildCatalog builds a Catalog from a ForkliftController CRD object.
func BuildCatalog(crd *unstructured.Unstructured) (*Catalog, error) {
	props, version, err := specProperties(crd)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the ForkliftController CRD schema: %w", err)
	}
	klog.V(2).Infof("using ForkliftController CRD version %s (%d spec fields)", version, len(props))

	catalog := &Catalog{
		all: make(map[string]SettingDefinition, len(props)),
	}
	for name, raw := range props {
		prop, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		def := settingDefinitionFromSchema(name, prop)
		def.Hidden = def.Category != CategoryFeature
		catalog.all[name] = def
	}
	return catalog, nil
}

// SettingDefinitions returns the settings visible with the given scope.
// If all is true, every setting in the cluster schema is returned (including
// hidden ones). Otherwise only the feature-category (feature flags) settings
// are returned; everything else is hidden and only shown with --all.
func (c *Catalog) SettingDefinitions(all bool) map[string]SettingDefinition {
	if all {
		return c.all
	}
	result := map[string]SettingDefinition{}
	for name, def := range c.all {
		if def.Category == CategoryFeature {
			result[name] = def
		}
	}
	return result
}

// Get returns the definition of any setting present in the cluster schema,
// regardless of curation or hidden status.
func (c *Catalog) Get(name string) (SettingDefinition, bool) {
	def, ok := c.all[name]
	return def, ok
}

// IsHidden reports whether the setting is hidden from the default view.
func (c *Catalog) IsHidden(name string) bool {
	def, ok := c.all[name]
	return ok && def.Hidden
}

// Names returns the setting names visible with the given scope, ordered by
// category (CategoryOrder) and sorted alphabetically within each category.
func (c *Catalog) Names(all bool) []string {
	defs := c.SettingDefinitions(all)
	var names []string
	for _, category := range CategoryOrder {
		var categoryNames []string
		for name, def := range defs {
			if def.Category == category {
				categoryNames = append(categoryNames, name)
			}
		}
		sort.Strings(categoryNames)
		names = append(names, categoryNames...)
	}
	// Any category not covered by CategoryOrder (defensive) goes last.
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		seen[n] = true
	}
	var rest []string
	for name := range defs {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(names, rest...)
}

// CategoryOf returns the display category of a setting, falling back to
// CategoryUnclassified for unknown names.
func CategoryOf(name string) SettingCategory {
	if cat, ok := categoryByName[name]; ok {
		return cat
	}
	return CategoryUnclassified
}

// specProperties extracts properties.spec.properties from the CRD, preferring
// the v1beta1 version when served, falling back to the first served version.
func specProperties(crd *unstructured.Unstructured) (map[string]interface{}, string, error) {
	versions, found, err := unstructured.NestedSlice(crd.Object, "spec", "versions")
	if err != nil || !found || len(versions) == 0 {
		return nil, "", fmt.Errorf("CRD has no versions")
	}

	type versionEntry struct {
		name   string
		served bool
		schema map[string]interface{}
	}
	entries := make([]versionEntry, 0, len(versions))
	for _, v := range versions {
		m, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		served, _ := m["served"].(bool)
		schema, _ := m["schema"].(map[string]interface{})
		if name == "" || schema == nil {
			continue
		}
		entries = append(entries, versionEntry{name: name, served: served, schema: schema})
	}
	if len(entries) == 0 {
		return nil, "", fmt.Errorf("CRD has no usable versions with schemas")
	}

	var chosen *versionEntry
	for i := range entries {
		if entries[i].name == "v1beta1" && entries[i].served {
			chosen = &entries[i]
			break
		}
	}
	if chosen == nil {
		for i := range entries {
			if entries[i].served {
				chosen = &entries[i]
				break
			}
		}
	}
	if chosen == nil {
		chosen = &entries[0]
	}

	props, found, err := unstructured.NestedMap(chosen.schema, "openAPIV3Schema", "properties", "spec", "properties")
	if err != nil || !found {
		return nil, "", fmt.Errorf("CRD version %s has no spec properties in its schema", chosen.name)
	}
	return props, chosen.name, nil
}

// settingDefinitionFromSchema converts one OpenAPI v3 property of the spec
// into a SettingDefinition.
func settingDefinitionFromSchema(name string, prop map[string]interface{}) SettingDefinition {
	def := SettingDefinition{
		Name:        name,
		Description: strings.TrimRight(stringProp(prop, "description"), "\n"),
		Category:    CategoryOf(name),
	}

	propType, _ := prop["type"].(string)
	enumValues, _ := prop["enum"].([]interface{})

	switch {
	case (propType == "string" && isBoolEnum(enumValues)) || propType == "boolean":
		def.Type = TypeBool
		def.Default = boolDefault(prop["default"])
	case propType == "integer":
		def.Type = TypeInt
		def.Default = intDefault(prop["default"])
	case propType == "number":
		def.Type = TypeFloat
		def.Default = floatDefault(prop["default"])
	case propType == "array" && arrayItemsType(prop) == "string":
		def.Type = TypeStringSlice
		def.Default = nil
	default:
		def.Type = TypeString
		if v, ok := prop["default"].(string); ok {
			def.Default = v
		}
	}
	return def
}

func stringProp(prop map[string]interface{}, key string) string {
	v, _ := prop[key].(string)
	return v
}

// isBoolEnum reports whether the enum is exactly ["true", "false"] (the
// kubebuilder representation of a boolean field in this CRD).
func isBoolEnum(values []interface{}) bool {
	if len(values) != 2 {
		return false
	}
	hasTrue, hasFalse := false, false
	for _, v := range values {
		switch v {
		case "true":
			hasTrue = true
		case "false":
			hasFalse = true
		}
	}
	return hasTrue && hasFalse
}

func arrayItemsType(prop map[string]interface{}) string {
	items, ok := prop["items"].(map[string]interface{})
	if !ok {
		return ""
	}
	t, _ := items["type"].(string)
	return t
}

// boolDefault normalises the CRD's string boolean defaults ("true"/"false")
// to real booleans. Native boolean defaults are passed through.
func boolDefault(v interface{}) interface{} {
	switch value := v.(type) {
	case bool:
		return value
	case string:
		switch strings.ToLower(value) {
		case "true":
			return true
		case "false":
			return false
		}
	}
	return nil
}

func intDefault(v interface{}) interface{} {
	switch value := v.(type) {
	case int64:
		return int(value)
	case float64:
		return int(value)
	case int:
		return value
	}
	return nil
}

func floatDefault(v interface{}) interface{} {
	switch value := v.(type) {
	case int64:
		return float64(value)
	case float64:
		return value
	case int:
		return float64(value)
	}
	return nil
}
