package flags

import (
	"strings"
	"testing"
)

func TestMigrationTypeFlagAcceptsTemplate(t *testing.T) {
	flag := NewMigrationTypeFlag()
	if err := flag.Set("template"); err != nil {
		t.Fatalf("expected 'template' to be a valid migration type, got error: %v", err)
	}
	if got := string(flag.GetValue()); got != "template" {
		t.Errorf("GetValue() = %q, want %q", got, "template")
	}
}

func TestMigrationTypeFlagRejectsInvalid(t *testing.T) {
	flag := NewMigrationTypeFlag()
	err := flag.Set("bogus")
	if err == nil {
		t.Fatalf("expected error for invalid migration type")
	}
	if !strings.Contains(err.Error(), "template") {
		t.Errorf("error message should list 'template' as a valid value, got: %v", err)
	}
}

func TestMigrationTypeFlagValidValues(t *testing.T) {
	flag := NewMigrationTypeFlag()
	values := flag.GetValidValues()
	found := false
	for _, v := range values {
		if v == "template" {
			found = true
		}
	}
	if !found {
		t.Errorf("GetValidValues() = %v, want it to contain 'template'", values)
	}
}
