package sqlx

import (
	"strings"
	"testing"
)

// TestTaskSQL05 covers the trailing-whitespace bulk named insert bug:
// a bulk named insert whose VALUES tuple is followed by trailing whitespace
// (space / newline) must still be expanded into one value tuple per row.
// It verifies the public behavior of sqlx.Named with a slice argument,
// comparing the bound result of the same SQL with no trailing whitespace,
// a trailing space and a trailing newline.
func TestTaskSQL05(t *testing.T) {
	type person struct {
		FirstName string `db:"first_name"`
		LastName  string `db:"last_name"`
	}
	sls := []person{
		{FirstName: "A", LastName: "B"},
		{FirstName: "C", LastName: "D"},
	}

	variants := []struct {
		name  string
		query string
	}{
		{"no-trailing", "INSERT INTO person (first_name, last_name) VALUES (:first_name, :last_name)"},
		{"trailing-space", "INSERT INTO person (first_name, last_name) VALUES (:first_name, :last_name) "},
		{"trailing-newline", "INSERT INTO person (first_name, last_name) VALUES (:first_name, :last_name)\n"},
	}

	for _, v := range variants {
		v := v
		t.Run(v.name, func(t *testing.T) {
			q, args, err := Named(v.query, sls)
			if err != nil {
				t.Fatalf("Named() returned error: %v", err)
			}
			if len(args) != 4 {
				t.Fatalf("args count = %d, want 4 (2 rows x 2 fields); query = %q", len(args), q)
			}
			if got := strings.Count(q, "(?, ?)"); got != 2 {
				t.Fatalf("expanded query %q contains %d value tuple(s), want 2", q, got)
			}
		})
	}
}
