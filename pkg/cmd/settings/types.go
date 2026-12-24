// Package settings provides types and utilities for managing ForkliftController settings.
//
// The available settings are discovered from the cluster at runtime (see
// catalog.go): the ForkliftController CRD schema is the source of truth for
// which settings exist, their types, defaults, and descriptions.
// categoryByName only provides best-effort display grouping; unknown fields
// are shown as CategoryUnclassified.
package settings

// SettingType represents the data type of a setting.
type SettingType string

const (
	TypeString      SettingType = "string"
	TypeBool        SettingType = "bool"
	TypeInt         SettingType = "int"
	TypeFloat       SettingType = "float"
	TypeStringSlice SettingType = "string-slice"
)

// SettingCategory represents the category of a setting.
type SettingCategory string

const (
	CategoryImage        SettingCategory = "image"
	CategoryFeature      SettingCategory = "feature"
	CategoryPerformance  SettingCategory = "performance"
	CategoryDebug        SettingCategory = "debug"
	CategoryVirtV2V      SettingCategory = "virt-v2v"
	CategoryPopulator    SettingCategory = "populator"
	CategoryHook         SettingCategory = "hook"
	CategoryOVA          SettingCategory = "ova"
	CategoryHyperV       SettingCategory = "hyperv"
	CategoryController   SettingCategory = "controller"
	CategoryInventory    SettingCategory = "inventory"
	CategoryAPI          SettingCategory = "api"
	CategoryUIPlugin     SettingCategory = "ui-plugin"
	CategoryValidation   SettingCategory = "validation"
	CategoryCLIDownload  SettingCategory = "cli-download"
	CategoryMCP          SettingCategory = "mcp-server"
	CategoryOVAProxy     SettingCategory = "ova-proxy"
	CategoryConfigMaps   SettingCategory = "configmaps"
	CategoryAdvanced     SettingCategory = "advanced"
	CategoryAAP          SettingCategory = "aap"
	CategoryUnclassified SettingCategory = "unclassified"
)

// SettingDefinition defines metadata for a ForkliftController setting.
type SettingDefinition struct {
	Name        string
	Type        SettingType
	Default     interface{}
	Description string
	Category    SettingCategory
	// Hidden is true when the operator CSV marks the field with a
	// com.tectonic.ui:hidden x-descriptor. Hidden settings are only
	// shown with --all.
	Hidden bool
}

// SettingValue represents a setting with its current and default values.
type SettingValue struct {
	Name       string
	Value      interface{}
	Default    interface{}
	IsSet      bool
	Definition SettingDefinition
}

// CategoryOrder defines the display order for categories.
var CategoryOrder = []SettingCategory{
	CategoryImage,
	CategoryFeature,
	CategoryPerformance,
	CategoryDebug,
	CategoryVirtV2V,
	CategoryPopulator,
	CategoryHook,
	CategoryOVA,
	CategoryHyperV,
	CategoryController,
	CategoryInventory,
	CategoryAPI,
	CategoryUIPlugin,
	CategoryValidation,
	CategoryCLIDownload,
	CategoryMCP,
	CategoryOVAProxy,
	CategoryConfigMaps,
	CategoryAdvanced,
	CategoryAAP,
	CategoryUnclassified,
}
