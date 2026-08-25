package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	h, err := Hash("secret", "long-enough")
	if err != nil {
		t.Fatal(err)
	}
	if !Verify("secret", "long-enough", h) {
		t.Fatal("verification failed")
	}
	if Verify("secret", "different", h) {
		t.Fatal("different password passed")
	}
	if Verify("wrong", "long-enough", h) {
		t.Fatal("wrong secret passed")
	}
}
func TestWeakPassword(t *testing.T) {
	for _, v := range []string{"", "short", "1234567"} {
		if _, err := Hash("s", v); err != ErrWeak {
			t.Fatalf("%q: %v", v, err)
		}
	}
}
