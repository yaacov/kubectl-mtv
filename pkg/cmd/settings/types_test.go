package settings

import (
	"testing"
)

// --- Default view (feature category) ---

func TestDefaultView_AllFeatureCategoryAndVisible(t *testing.T) {
	catalog := loadFixtureCatalog(t)
	defaultDefs := catalog.SettingDefinitions(false)
	if len(defaultDefs) == 0 {
		t.Fatal("default view is empty; expected feature-category settings")
	}
	for name, def := range defaultDefs {
		if def.Hidden {
			t.Errorf("feature setting %q is hidden", name)
		}
		if def.Category != CategoryFeature {
			t.Errorf("default view setting %q has category %q, want %q", name, def.Category, CategoryFeature)
		}
	}
}

// --- CategoryOrder ---

func TestCategoryOrder_ContainsExpectedCategories(t *testing.T) {
	expected := map[SettingCategory]bool{
		CategoryImage:        true,
		CategoryFeature:      true,
		CategoryPerformance:  true,
		CategoryDebug:        true,
		CategoryVirtV2V:      true,
		CategoryPopulator:    true,
		CategoryHook:         true,
		CategoryOVA:          true,
		CategoryHyperV:       true,
		CategoryController:   true,
		CategoryInventory:    true,
		CategoryAPI:          true,
		CategoryUIPlugin:     true,
		CategoryValidation:   true,
		CategoryCLIDownload:  true,
		CategoryMCP:          true,
		CategoryOVAProxy:     true,
		CategoryConfigMaps:   true,
		CategoryAdvanced:     true,
		CategoryAAP:          true,
		CategoryUnclassified: true,
	}

	if len(CategoryOrder) != len(expected) {
		t.Errorf("CategoryOrder has %d entries, want %d", len(CategoryOrder), len(expected))
	}
	seen := map[SettingCategory]bool{}
	for _, cat := range CategoryOrder {
		if !expected[cat] {
			t.Errorf("unexpected category %q in CategoryOrder", cat)
		}
		if seen[cat] {
			t.Errorf("duplicate category %q in CategoryOrder", cat)
		}
		seen[cat] = true
		delete(expected, cat)
	}
	for cat := range expected {
		t.Errorf("missing category %q in CategoryOrder", cat)
	}
}

// --- SettingDefinition consistency (fixture catalog) ---

func TestDiscoveredSettings_NameFieldConsistency(t *testing.T) {
	catalog := loadFixtureCatalog(t)
	for key, def := range catalog.all {
		if key != def.Name {
			t.Errorf("catalog key %q != def.Name %q", key, def.Name)
		}
		if def.Description == "" {
			t.Errorf("catalog[%q] has empty Description", key)
		}
		if !isValidSettingType(def.Type) {
			t.Errorf("catalog[%q] has invalid Type %q", key, def.Type)
		}
	}
}

func TestCategoryOf_KnownAndUnknown(t *testing.T) {
	if got := CategoryOf("vddk_image"); got != CategoryImage {
		t.Errorf("CategoryOf(vddk_image) = %q, want %q", got, CategoryImage)
	}
	if got := CategoryOf("nonexistent_field_zzz"); got != CategoryUnclassified {
		t.Errorf("CategoryOf(nonexistent) = %q, want %q", got, CategoryUnclassified)
	}
}

// isValidSettingType reports whether t is a known SettingType.
func isValidSettingType(t SettingType) bool {
	switch t {
	case TypeString, TypeBool, TypeInt, TypeFloat, TypeStringSlice:
		return true
	default:
		return false
	}
}
