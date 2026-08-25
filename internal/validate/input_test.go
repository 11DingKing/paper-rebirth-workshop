package validate

import "testing"

func TestEmailValidation(t *testing.T) {
	valid := []string{"a@example.com", "paper@atelier.cn", "x+y@z.io"}
	for _, v := range valid {
		if err := Email(v); err != nil {
			t.Fatalf("%s: %v", v, err)
		}
	}
	invalid := []string{"", "plain", "a@", "@b.com", "a b@example.com"}
	for _, v := range invalid {
		if Email(v) == nil {
			t.Fatalf("%s accepted", v)
		}
	}
}
func TestTextValidation(t *testing.T) {
	if Text("彩纸", 4) != nil {
		t.Fatal("unicode text rejected")
	}
	if Text("", 10) == nil {
		t.Fatal("empty accepted")
	}
	if Text("abcd", 3) == nil {
		t.Fatal("long text accepted")
	}
	if Text("  ok  ", 2) != nil {
		t.Fatal("trimmed length wrong")
	}
}
func TestPositive(t *testing.T) {
	for _, n := range []int{1, 2, 100} {
		if Positive(n) != nil {
			t.Fatalf("%d rejected", n)
		}
	}
	for _, n := range []int{0, -1, -99} {
		if Positive(n) == nil {
			t.Fatalf("%d accepted", n)
		}
	}
}
func TestPage(t *testing.T) {
	cases := []struct{ l, o, wl, wo int }{{0, -1, 20, 0}, {1, 2, 1, 2}, {101, 3, 100, 3}, {50, -5, 50, 0}}
	for _, c := range cases {
		l, o := Page(c.l, c.o)
		if l != c.wl || o != c.wo {
			t.Fatalf("got %d,%d", l, o)
		}
	}
}
func TestStatus(t *testing.T) {
	if !Status("ready", "received", "ready") {
		t.Fatal("ready rejected")
	}
	if Status("lost", "received", "ready") {
		t.Fatal("lost accepted")
	}
}
