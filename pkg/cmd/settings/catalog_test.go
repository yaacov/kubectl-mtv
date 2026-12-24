package settings

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func loadFixture(t *testing.T, name string) *unstructured.Unstructured {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return &unstructured.Unstructured{Object: obj}
}

func loadFixtureCatalog(t *testing.T) *Catalog {
	t.Helper()
	crd := loadFixture(t, "forkliftcontroller_crd.json")
	catalog, err := BuildCatalog(crd)
	if err != nil {
		t.Fatalf("BuildCatalog: %v", err)
	}
	return catalog
}

// --- BuildCatalog from fixtures ---

func TestBuildCatalog_DiscoversAllCRDFields(t *testing.T) {
	catalog := loadFixtureCatalog(t)

	crdProps := specPropertiesFromFixture(t)
	if got := len(catalog.all); got != len(crdProps) {
		t.Errorf("catalog has %d settings, want %d (all CRD spec fields)", got, len(crdProps))
	}
	for name := range crdProps {
		if _, ok := catalog.all[name]; !ok {
			t.Errorf("catalog missing CRD field %q", name)
		}
	}
}

func specPropertiesFromFixture(t *testing.T) map[string]interface{} {
	t.Helper()
	crd := loadFixture(t, "forkliftcontroller_crd.json")
	props, version, err := specProperties(crd)
	if err != nil {
		t.Fatalf("specProperties: %v", err)
	}
	if version != "v1beta1" {
		t.Fatalf("specProperties version = %q, want v1beta1", version)
	}
	return props
}

func TestBuildCatalog_TypeMapping(t *testing.T) {
	catalog := loadFixtureCatalog(t)

	cases := map[string]SettingType{
		"feature_copy_offload":                       TypeBool,        // string + enum ["true","false"]
		"controller_max_vm_inflight":                 TypeInt,         // integer int32
		"controller_hyperv_warm_copy_scratch_factor": TypeFloat,       // number
		"controller_cors_allowed_origins":            TypeStringSlice, // array of string
		"vddk_image":                                 TypeString,
		"aap_url":                                    TypeString,
	}
	for name, want := range cases {
		def, ok := catalog.Get(name)
		if !ok {
			t.Errorf("setting %q not discovered", name)
			continue
		}
		if def.Type != want {
			t.Errorf("%s: type = %q, want %q", name, def.Type, want)
		}
	}
}

func TestBuildCatalog_BoolDefaultNormalized(t *testing.T) {
	catalog := loadFixtureCatalog(t)

	for name, def := range catalog.all {
		if def.Type != TypeBool {
			continue
		}
		if def.Default == nil {
			continue // optional bools may have no default
		}
		if _, ok := def.Default.(bool); !ok {
			t.Errorf("bool setting %q has non-bool default %v (%T)", name, def.Default, def.Default)
		}
	}

	def, ok := catalog.Get("feature_copy_offload")
	if !ok {
		t.Fatal("feature_copy_offload not discovered")
	}
	if def.Default != true {
		t.Errorf("feature_copy_offload default = %v, want true", def.Default)
	}
}

func TestBuildCatalog_IntAndFloatDefaults(t *testing.T) {
	catalog := loadFixtureCatalog(t)

	def, ok := catalog.Get("controller_max_vm_inflight")
	if !ok {
		t.Fatal("controller_max_vm_inflight not discovered")
	}
	if def.Default != 20 {
		t.Errorf("controller_max_vm_inflight default = %v (%T), want int 20", def.Default, def.Default)
	}

	// This field has no default in the CRD schema (the operator defaults it
	// at runtime); the description documents "Defaults to 0.3 when unset".
	def, ok = catalog.Get("controller_hyperv_warm_copy_scratch_factor")
	if !ok {
		t.Fatal("controller_hyperv_warm_copy_scratch_factor not discovered")
	}
	if def.Default != nil {
		t.Errorf("controller_hyperv_warm_copy_scratch_factor default = %v, want nil (no CRD default)", def.Default)
	}
	if !strings.Contains(def.Description, "Defaults to 0.3 when unset") {
		t.Errorf("controller_hyperv_warm_copy_scratch_factor description should document the runtime default, got: %q", def.Description)
	}
}

func TestBuildCatalog_DescriptionsPresent(t *testing.T) {
	catalog := loadFixtureCatalog(t)
	for name, def := range catalog.all {
		if def.Description == "" {
			t.Errorf("setting %q has empty description", name)
		}
	}
}

func TestBuildCatalog_DefaultViewIsFeatureCategory(t *testing.T) {
	catalog := loadFixtureCatalog(t)

	hiddenCount := 0
	for _, def := range catalog.all {
		if def.Hidden {
			hiddenCount++
		}
	}
	if hiddenCount == 0 {
		t.Fatal("expected hidden fields in the catalog")
	}

	defaultDefs := catalog.SettingDefinitions(false)
	allDefs := catalog.SettingDefinitions(true)
	if len(allDefs) != len(catalog.all) {
		t.Errorf("SettingDefinitions(true) returned %d, want %d", len(allDefs), len(catalog.all))
	}
	for name, def := range defaultDefs {
		if def.Hidden {
			t.Errorf("hidden setting %q present in default definitions", name)
		}
		if def.Category != CategoryFeature {
			t.Errorf("default view setting %q has category %q, want %q", name, def.Category, CategoryFeature)
		}
	}
	// Every feature-category setting in the CRD must be in the default view.
	for name, def := range catalog.all {
		if def.Category != CategoryFeature {
			continue
		}
		if _, ok := defaultDefs[name]; !ok {
			t.Errorf("feature-category setting %q missing from default definitions", name)
		}
	}
}

func TestBuildCatalog_VisibleSpotChecks(t *testing.T) {
	catalog := loadFixtureCatalog(t)
	visible := []string{"feature_copy_offload", "feature_copy_appliance", "controller_ovirt_warm_migration", "controller_vsphere_incremental_backup", "wait_for_final_snapshot_consolidation"}
	hidden := []string{"aap_url", "vddk_image", "controller_log_level", "controller_multus_network_name_always_qualified", "mcp_server_lightspeed_integration"}
	for _, name := range visible {
		if def, ok := catalog.Get(name); !ok || def.Hidden {
			t.Errorf("expected %q to be visible (feature category)", name)
		}
	}
	for _, name := range hidden {
		if def, ok := catalog.Get(name); !ok || !def.Hidden {
			t.Errorf("expected %q to be hidden", name)
		}
	}
}

func TestCatalogNames_Ordering(t *testing.T) {
	catalog := loadFixtureCatalog(t)

	for _, scope := range []bool{false, true} {
		names := catalog.Names(scope)
		if len(names) == 0 {
			t.Fatalf("Names(%v) returned nothing", scope)
		}
		defs := catalog.SettingDefinitions(scope)
		if len(names) != len(defs) {
			t.Fatalf("Names(%v) returned %d names, want %d", scope, len(names), len(defs))
		}

		// Ordering must follow CategoryOrder, alphabetical within a category.
		order := map[SettingCategory]int{}
		for i, cat := range CategoryOrder {
			order[cat] = i
		}
		byCat := map[SettingCategory][]string{}
		lastOrder := -1
		for _, name := range names {
			cat := defs[name].Category
			byCat[cat] = append(byCat[cat], name)
			if order[cat] < lastOrder {
				t.Errorf("Names(%v): category %q out of CategoryOrder at %q", scope, cat, name)
			}
			lastOrder = order[cat]
		}
		for cat, catNames := range byCat {
			if !sort.StringsAreSorted(catNames) {
				t.Errorf("Names(%v): category %q not sorted: %v", scope, cat, catNames)
			}
		}
	}
}

// --- Category assignment ---

func TestBuildCatalog_UnknownFieldGetsUnclassified(t *testing.T) {
	def := settingDefinitionFromSchema("some_brand_new_field_xyz", map[string]interface{}{
		"type":        "string",
		"description": "brand new",
	})
	if def.Category != CategoryUnclassified {
		t.Errorf("unknown field category = %q, want %q", def.Category, CategoryUnclassified)
	}
}

// --- Curated lists must exist in the CRD (investigate, don't silently ignore) ---

// If this test fails, a pinned category refers to a field no longer present
// in the installed ForkliftController CRD. Investigate: was the field removed
// or renamed upstream? Update categoryByName accordingly.
func TestCategoryByName_AllExistInCRD(t *testing.T) {
	props := specPropertiesFromFixture(t)
	for name := range categoryByName {
		if _, ok := props[name]; !ok {
			t.Errorf("categoryByName entry %q not found in the ForkliftController CRD schema — investigate whether it was removed or renamed upstream", name)
		}
	}
}

// Every category pinned in categoryByName must be a known category.
func TestCategoryByName_KnownCategories(t *testing.T) {
	known := map[SettingCategory]bool{}
	for _, cat := range CategoryOrder {
		known[cat] = true
	}
	for name, cat := range categoryByName {
		if !known[cat] {
			t.Errorf("categoryByName[%q] = %q, not in CategoryOrder", name, cat)
		}
	}
}

// --- specProperties version selection ---

func TestSpecProperties_PrefersV1beta1(t *testing.T) {
	crd := loadFixture(t, "forkliftcontroller_crd.json")
	_, version, err := specProperties(crd)
	if err != nil {
		t.Fatalf("specProperties: %v", err)
	}
	if version != "v1beta1" {
		t.Errorf("version = %q, want v1beta1", version)
	}
}

func TestSpecProperties_MissingSpecProperties(t *testing.T) {
	crd := &unstructured.Unstructured{Object: map[string]interface{}{
		"spec": map[string]interface{}{
			"versions": []interface{}{
				map[string]interface{}{
					"name":   "v1beta1",
					"served": true,
					"schema": map[string]interface{}{"openAPIV3Schema": map[string]interface{}{"type": "object"}},
				},
			},
		},
	}}
	if _, _, err := specProperties(crd); err == nil {
		t.Fatal("expected error for CRD without spec properties")
	}
}
