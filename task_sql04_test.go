package sqlx

import "testing"

// TestTaskSQL04GodrorDefaultBind verifies, through public behavior only, that
// the "godror" (Oracle) driver is registered to the NAMED default bind type.
// With the correct default mapping, querying BindType("godror") and running
// Rebind must yield colon-numbered placeholders (:arg1, :arg2) instead of
// keeping the erroneous question-mark placeholders.
func TestTaskSQL04GodrorDefaultBind(t *testing.T) {
	const query = "select id, name from users where id = ? and name = ?"

	got := Rebind(BindType("godror"), query)
	want := "select id, name from users where id = :arg1 and name = :arg2"
	if got != want {
		t.Fatalf("Rebind(BindType(\"godror\"), %q) = %q, want %q (godror driver must default to the NAMED bind type)", query, got, want)
	}
}
