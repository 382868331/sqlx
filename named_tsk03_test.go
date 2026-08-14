package sqlx

import (
	"strings"
	"testing"
)

// TestTaskSQL03BulkBindNamed covers the target phenomenon of task SQL03:
// bulk (slice) named binding mis-parses three classes of INSERT queries -
// single column inserts, single-level function calls in the VALUES clause,
// and VALUES(...) functions inside an ON DUPLICATE KEY UPDATE clause -
// causing the parameter group expansion to fail.
//
// It verifies the public behavior of Named() with a slice argument:
// the bound query must contain the expected number of '?' placeholders and
// the argument list must have the expected size, the parentheses must stay
// balanced, and the trailing ON DUPLICATE KEY clause must not be duplicated.
func TestTaskSQL03BulkBindNamed(t *testing.T) {
	type tc struct {
		name             string
		query            string
		rows             []map[string]interface{}
		wantPlaceholders int
		wantArgs         int
	}

	cases := []tc{
		{
			name:             "single column insert",
			query:            "INSERT INTO foo (a) VALUES(:a)",
			rows:             []map[string]interface{}{{"a": 1}, {"a": 2}},
			wantPlaceholders: 2,
			wantArgs:         2,
		},
		{
			name:             "one level function call",
			query:            "INSERT INTO foo (a, b) VALUES(:a, NOW(:b))",
			rows:             []map[string]interface{}{{"a": 1, "b": 2}, {"a": 3, "b": 4}},
			wantPlaceholders: 4,
			wantArgs:         4,
		},
		{
			name:             "values function in on duplicate key",
			query:            "INSERT INTO foo (a, b) VALUES(:a, :b) ON DUPLICATE KEY UPDATE b=VALUES(b)",
			rows:             []map[string]interface{}{{"a": 1, "b": 2}, {"a": 3, "b": 4}},
			wantPlaceholders: 4,
			wantArgs:         4,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bound, args, err := Named(c.query, c.rows)
			if err != nil {
				t.Fatalf("Named() returned an error: %v", err)
			}
			if got := strings.Count(bound, "?"); got != c.wantPlaceholders {
				t.Fatalf("bound query has %d placeholders, want %d; bound=%q args=%d", got, c.wantPlaceholders, bound, len(args))
			}
			if len(args) != c.wantArgs {
				t.Fatalf("Named() returned %d args, want %d; bound=%q", len(args), c.wantArgs, bound)
			}
			if strings.Count(bound, "(") != strings.Count(bound, ")") {
				t.Fatalf("bound query has unbalanced parentheses: %q", bound)
			}
			if strings.Contains(bound, "ON DUPLICATE KEY") && strings.Count(bound, "ON DUPLICATE KEY") != 1 {
				t.Fatalf("bound query must contain exactly one ON DUPLICATE KEY clause: %q", bound)
			}
		})
	}
}
