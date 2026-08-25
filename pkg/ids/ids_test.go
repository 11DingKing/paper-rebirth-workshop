package ids

import "testing"

func TestNewIDs(t *testing.T) {
	for _, prefix := range []string{"job", "project", "material"} {
		id, err := New(prefix)
		if err != nil {
			t.Fatal(err)
		}
		if !Valid(id, prefix) {
			t.Fatalf("%s invalid", id)
		}
		if Valid(id, "other") {
			t.Fatal("wrong prefix valid")
		}
	}
}
func TestInvalidIDs(t *testing.T) {
	for _, id := range []string{"", "job", "job_x", "job_zzzz", "job_00000000000000000000000"} {
		if Valid(id, "job") {
			t.Fatalf("%s valid", id)
		}
	}
}
func TestMust(t *testing.T) {
	id := Must("audit")
	if !Valid(id, "audit") {
		t.Fatal("must id invalid")
	}
}
