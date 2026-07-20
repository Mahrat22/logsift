package stats

import "testing"

func TestSignature(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			"request 4821 failed after 512ms",
			"request # failed after #ms",
		},
		{
			`user "f47ac10b-58cc-4372-a567-0e02b2c3d479" not found`,
			`user "#" not found`,
		},
		{
			"pointer at 0xDEADBEEF is invalid",
			"pointer at # is invalid",
		},
		{
			"connection refused",
			"connection refused",
		},
		{
			"request  1  and  2   spaced",
			"request # and # spaced",
		},
	}

	for _, c := range cases {
		got := Signature(c.in)
		if got != c.want {
			t.Errorf("Signature(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSignature_GroupsSimilarMessages(t *testing.T) {
	a := Signature("request 1001 timed out after 5000ms")
	b := Signature("request 9999 timed out after 5000ms")
	if a != b {
		t.Errorf("expected signatures to match: %q vs %q", a, b)
	}
}
