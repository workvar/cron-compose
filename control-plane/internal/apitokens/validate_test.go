package apitokens

import (
	"strings"
	"testing"
	"time"
)

func TestValidateDefaultsAndTrims(t *testing.T) {
	name, role, exp, err := validate(CreateInput{Name: "  laptop  "}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if name != "laptop" || role != "viewer" || exp != nil {
		t.Fatalf("got name=%q role=%q exp=%v", name, role, exp)
	}
}

func TestValidateExpiry(t *testing.T) {
	_, _, exp, err := validate(CreateInput{Name: "a", ExpiresInDays: 30}, "viewer")
	if err != nil || exp == nil {
		t.Fatalf("exp=%v err=%v", exp, err)
	}
	want := time.Now().Add(30 * 24 * time.Hour)
	if d := exp.Sub(want); d > time.Minute || d < -time.Minute {
		t.Fatalf("expiry off by %s", d)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct {
		name   string
		in     CreateInput
		caller string
		want   string
	}{
		{"empty name", CreateInput{Name: "   "}, "admin", "name is required"},
		{"long name", CreateInput{Name: strings.Repeat("x", maxNameLen+1)}, "admin", "too long"},
		{"owner role", CreateInput{Name: "a", Role: "owner"}, "owner", "role must be"},
		{"unknown role", CreateInput{Name: "a", Role: "root"}, "admin", "role must be"},
		{"above caller", CreateInput{Name: "a", Role: "admin"}, "operator", "higher role"},
		{"negative expiry", CreateInput{Name: "a", ExpiresInDays: -1}, "admin", "out of range"},
		{"huge expiry", CreateInput{Name: "a", ExpiresInDays: maxExpiryDays + 1}, "admin", "out of range"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := validate(tc.in, tc.caller)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %q", err, tc.want)
			}
		})
	}
}

func TestEffectiveRoleIsTheLowerOfTheTwo(t *testing.T) {
	cases := map[[2]string]string{
		{"admin", "viewer"}:      "viewer",
		{"viewer", "admin"}:      "viewer",
		{"owner", "admin"}:       "admin",
		{"operator", "operator"}: "operator",
	}
	for in, want := range cases {
		if got := effectiveRole(in[0], in[1]); got != want {
			t.Errorf("effectiveRole(%q,%q)=%q want %q", in[0], in[1], got, want)
		}
	}
}

func TestCanGrant(t *testing.T) {
	if !canGrant("owner", "admin") || !canGrant("operator", "viewer") {
		t.Fatal("expected grant to be allowed")
	}
	if canGrant("viewer", "operator") || canGrant("operator", "admin") {
		t.Fatal("expected grant to be refused")
	}
}

func TestGenerateAndHash(t *testing.T) {
	a, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := generate()
	if a == b {
		t.Fatal("tokens must be unique")
	}
	if !IsPAT(a) || IsPAT("ccdep_abc") {
		t.Fatal("IsPAT mismatch")
	}
	if len(a) != len(Prefix)+43 {
		t.Fatalf("unexpected token length %d", len(a))
	}
	if hash(a) == hash(b) || len(hash(a)) != 64 || hash(a) != hash(a) {
		t.Fatal("hash must be a stable 64-char hex digest")
	}
	if p := displayPrefix(a); p != a[:displayPrefixLen] || !strings.HasPrefix(p, Prefix) {
		t.Fatalf("displayPrefix=%q", p)
	}
	if displayPrefix("ccpat_") != "ccpat_" {
		t.Fatal("short input should be returned unchanged")
	}
}
