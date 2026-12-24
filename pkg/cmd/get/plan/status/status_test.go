package status

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func planWithType(t *testing.T, spec map[string]interface{}) *unstructured.Unstructured {
	t.Helper()
	plan := &unstructured.Unstructured{Object: map[string]interface{}{}}
	if spec != nil {
		plan.Object["spec"] = spec
	}
	return plan
}

func TestGetMigrationType(t *testing.T) {
	tests := []struct {
		name string
		spec map[string]interface{}
		want string
	}{
		{name: "empty spec defaults to cold", spec: nil, want: "cold"},
		{name: "explicit cold", spec: map[string]interface{}{"type": "cold"}, want: "cold"},
		{name: "warm", spec: map[string]interface{}{"type": "warm"}, want: "warm"},
		{name: "live", spec: map[string]interface{}{"type": "live"}, want: "live"},
		{name: "conversion", spec: map[string]interface{}{"type": "conversion"}, want: "conversion"},
		{name: "template", spec: map[string]interface{}{"type": "template"}, want: "template"},
		{name: "legacy warm bool", spec: map[string]interface{}{"warm": true}, want: "warm"},
		{name: "spec.type takes precedence over warm bool", spec: map[string]interface{}{"type": "template", "warm": true}, want: "template"},
		{name: "spec.type cold beats legacy warm bool", spec: map[string]interface{}{"type": "cold", "warm": true}, want: "cold"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetMigrationType(planWithType(t, tt.spec))
			if got != tt.want {
				t.Errorf("GetMigrationType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsWarmMigration(t *testing.T) {
	if IsWarmMigration(planWithType(t, map[string]interface{}{"type": "warm"})) != true {
		t.Errorf("expected warm plan to be reported as warm migration")
	}
	if IsWarmMigration(planWithType(t, map[string]interface{}{"type": "template"})) != false {
		t.Errorf("expected template plan not to be reported as warm migration")
	}
}
