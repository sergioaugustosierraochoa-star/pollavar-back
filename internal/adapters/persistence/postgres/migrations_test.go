package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGlobalPredictionMigrationsAllowBooleanValueType(t *testing.T) {
	migrations := []string{
		"018_create_global_prediction_definitions.up.sql",
		"019_create_global_predictions.up.sql",
		"027_create_global_prediction_results.up.sql",
		"028_create_global_prediction_templates.up.sql",
	}

	for _, migration := range migrations {
		t.Run(migration, func(t *testing.T) {
			content := readMigrationForTest(t, migration)
			if !strings.Contains(content, "'boolean'") {
				t.Fatalf("%s should allow boolean value_type", migration)
			}
		})
	}
}

func TestGlobalPredictionValueMigrationsConstrainBooleanShape(t *testing.T) {
	migrations := []string{
		"019_create_global_predictions.up.sql",
		"027_create_global_prediction_results.up.sql",
	}

	for _, migration := range migrations {
		t.Run(migration, func(t *testing.T) {
			content := readMigrationForTest(t, migration)
			want := "value_type = 'boolean' AND value_text IS NULL AND value_number IN (0, 1) AND range_min IS NULL AND range_max IS NULL"
			if !strings.Contains(content, want) {
				t.Fatalf("%s should constrain boolean values to value_number 0/1 only", migration)
			}
		})
	}
}

func readMigrationForTest(t *testing.T, name string) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "..", "migrations", name)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration %s: %v", name, err)
	}

	return string(content)
}
