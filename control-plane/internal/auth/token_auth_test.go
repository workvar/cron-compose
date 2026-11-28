package auth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type stubTokens struct{ calls int }

func (s *stubTokens) ResolveToken(_ context.Context, raw string) (TokenIdentity, error) {
	s.calls++
	if raw == "ccpat_good" {
		return TokenIdentity{UserID: "u1", Role: "operator", TokenID: "t1"}, nil
	}
	return TokenIdentity{}, errors.New("invalid")
}

func echoIdentity(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"user": CurrentUserID(c), "role": CurrentRole(c),
		"via_token": ViaToken(c), "token": CurrentTokenID(c),
	})
}

func doReq(t *testing.T, app *fiber.App, authz string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestRequireAuthOrTokenAcceptsValidPAT(t *testing.T) {
	tokens := &stubTokens{}
	app := fiber.New()
	app.Use(RequireAuthOrToken([]byte("test-secret-at-least-16"), nil, nil, tokens))
	app.Get("/", echoIdentity)

	status, body := doReq(t, app, "Bearer ccpat_good")
	want := `{"role":"operator","token":"t1","user":"u1","via_token":true}`
	if status != 200 || body != want {
		t.Fatalf("status=%d body=%s", status, body)
	}
}

func TestRequireAuthOrTokenRejectsBadPAT(t *testing.T) {
	app := fiber.New()
	app.Use(RequireAuthOrToken([]byte("test-secret-at-least-16"), nil, nil, &stubTokens{}))
	app.Get("/", echoIdentity)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "bearer ccpat_bad")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 || resp.Header.Get("WWW-Authenticate") == "" {
		t.Fatalf("status=%d www-auth=%q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}
}

// Deploy tokens (ccdep_) and other bearer values are not PATs: the middleware must
// leave them alone and fall back to the session cookie.
func TestRequireAuthOrTokenIgnoresNonPATBearer(t *testing.T) {
	tokens := &stubTokens{}
	app := fiber.New()
	app.Use(RequireAuthOrToken([]byte("test-secret-at-least-16"), nil, nil, tokens))
	app.Get("/", echoIdentity)

	status, _ := doReq(t, app, "Bearer ccdep_123")
	if status != 401 || tokens.calls != 0 {
		t.Fatalf("status=%d resolver calls=%d", status, tokens.calls)
	}
}

func TestRequireAuthWithoutResolverIgnoresPAT(t *testing.T) {
	app := fiber.New()
	app.Use(RequireAuth([]byte("test-secret-at-least-16"), nil, nil))
	app.Get("/", echoIdentity)

	if status, _ := doReq(t, app, "Bearer ccpat_good"); status != 401 {
		t.Fatalf("status=%d want 401", status)
	}
}

func TestOptionalAuthOrTokenContinuesOnBadPAT(t *testing.T) {
	app := fiber.New()
	app.Use(OptionalAuthOrToken([]byte("test-secret-at-least-16"), nil, nil, &stubTokens{}))
	app.Get("/", echoIdentity)

	status, body := doReq(t, app, "Bearer ccpat_bad")
	if status != 200 || body != `{"role":"","token":"","user":"","via_token":false}` {
		t.Fatalf("status=%d body=%s", status, body)
	}
	status, body = doReq(t, app, "Bearer ccpat_good")
	if status != 200 || body != `{"role":"operator","token":"t1","user":"u1","via_token":true}` {
		t.Fatalf("status=%d body=%s", status, body)
	}
}
