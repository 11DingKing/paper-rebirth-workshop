package domain

import (
	"testing"
	"time"
)

func TestModelZeroValues(t *testing.T) {
	u := User{}
	if u.Active {
		t.Fatal("zero user active")
	}
	if u.Role != "" {
		t.Fatal("unexpected role")
	}
	j := RepairJob{}
	if j.Status != "" {
		t.Fatal("unexpected status")
	}
}
func TestTerminalAndActive(t *testing.T) {
	for _, s := range []JobStatus{JobReceived, JobSorting, JobRepairing, JobQualityPending, JobReady} {
		if Terminal(s) {
			t.Fatalf("%s terminal", s)
		}
		if !Active(s) {
			t.Fatalf("%s inactive", s)
		}
	}
	if !Terminal(JobDelivered) || Active(JobDelivered) {
		t.Fatal("delivered flags wrong")
	}
}
func TestRecipientValidation(t *testing.T) {
	for _, v := range []string{"阿兰", "Lin", "收件台-3"} {
		if !ValidateRecipient(v) {
			t.Fatalf("%q rejected", v)
		}
	}
	for _, v := range []string{"", "x"} {
		if ValidateRecipient(v) {
			t.Fatalf("%q accepted", v)
		}
	}
	if ValidateRecipient(string(make([]byte, 201))) {
		t.Fatal("long recipient accepted")
	}
}
func TestStatusNormalization(t *testing.T) {
	if NormalizeStatus(JobRepairing) != JobRepairing {
		t.Fatal("known status changed")
	}
	if NormalizeStatus(JobStatus("bad")) != JobReceived {
		t.Fatal("unknown status not normalized")
	}
	if len(NextStatuses(JobReceived)) != 1 {
		t.Fatal("wrong next status count")
	}
	_ = time.UTC
}
