package store

import (
	"context"
	"testing"
)

func TestConstraintChecks(t *testing.T) {
	d := testDB(t)
	if err := ValidateForeignKeys(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	n, err := CountTables(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if n < 11 {
		t.Fatalf("tables=%d", n)
	}
	if err := CheckJobConsistency(context.Background(), d, "missing"); err == nil {
		t.Fatal("missing job consistent")
	}
}
