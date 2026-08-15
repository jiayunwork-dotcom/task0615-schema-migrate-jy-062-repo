package seed

import (
	"testing"

	"github.com/schema-migrate/schema-migrate/internal/model"
)

func TestFilterByEnvironment_IncludesUnscopedSeeds(t *testing.T) {
	m := &Manager{}
	seeds := []model.Seed{
		{Name: "common", Environment: ""},
		{Name: "dev-only", Environment: "development"},
	}
	got := m.FilterByEnvironment(seeds, "development")
	var names []string
	for _, s := range got {
		names = append(names, s.Name)
	}
	hasCommon := false
	for _, n := range names {
		if n == "common" {
			hasCommon = true
		}
	}
	if !hasCommon {
		t.Fatalf("unscoped seed should apply to development, got %v", names)
	}
}
