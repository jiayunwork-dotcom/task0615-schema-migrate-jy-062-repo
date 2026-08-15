package migration

import "testing"

func TestSanitizeMigrationName_TrimsBothEnds(t *testing.T) {
	got := sanitizeMigrationName("__Add Users__")
	if got != "add_users" {
		t.Fatalf("sanitizeMigrationName(__Add Users__)=%q, want add_users", got)
	}
}
