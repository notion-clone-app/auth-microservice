package migration

import "testing"

func TestLoadAllMigrationsRequiredBeforeOptional(t *testing.T) {
	migrations, err := loadMigrations([]Set{Required, Optional})
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}

	if len(migrations) != 3 {
		t.Fatalf("expected 3 migrations, got %d", len(migrations))
	}

	if migrations[0].set != Required || migrations[1].set != Required || migrations[2].set != Optional {
		t.Fatalf("unexpected migration order: %v, %v, %v", migrations[0].set, migrations[1].set, migrations[2].set)
	}
}

func TestSelectedSetsRejectsUnknownSet(t *testing.T) {
	if _, err := selectedSets(Set("unknown")); err == nil {
		t.Fatal("expected an error for an unknown migration set")
	}
}
