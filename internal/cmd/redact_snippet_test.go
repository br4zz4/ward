package cmd

import (
	"testing"

	"github.com/br4zz4/ward/internal/secrets"
)

func TestRedactSnippet(t *testing.T) {
	pin := secrets.Origin{Key: "pin", Value: "1234", Leaf: true, Snippet: "pin: 1234 # code"}
	token := secrets.Origin{Key: "token", Value: "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2", Leaf: true, Snippet: `token: "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"`}
	fileSecret := secrets.Origin{Key: "cred_json", Value: "token=abc123; note: x", Leaf: true, Snippet: "token=abc123; note: x"}
	mapOrigin := secrets.Origin{Key: "db", Leaf: false, Snippet: "db:"}
	cases := []struct {
		name   string
		mode   string
		reveal bool
		origin secrets.Origin
		want   string
	}{
		{"outside AI mode keeps the raw line when values are shown", "0", true, pin, "pin: 1234 # code"},
		{"outside AI mode masks by default", "0", false, pin, "pin: … (4 chars)"},
		{"strict hides a short value", "strict", false, pin, "pin: <sensitive>"},
		{"masked length comes from the parsed value", "masked", false, pin, "pin: … (4 chars)"},
		{"masked long value", "masked", false, token, "token: tok_…a9f2 (51 chars)"},
		{"strict file secret", "strict", false, fileSecret, "cred_json: <sensitive>"},
		{"masked file secret never prints the raw line", "masked", false, fileSecret, "cred_json: to… x (21 chars)"},
		{"map origin shows only the key", "strict", false, mapOrigin, "db:"},
		{"empty snippet stays empty", "strict", false, secrets.Origin{}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			t.Setenv("WARD_AI_MODE", tc.mode)
			prev := maskValues
			t.Cleanup(func() { maskValues = prev })
			maskValues = !tc.reveal

			// act
			got := redactSnippet(tc.origin)

			// assert
			if got != tc.want {
				t.Errorf("redactSnippet = %q, want %q", got, tc.want)
			}
		})
	}
}
