package apitokens

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/croncompose/croncompose/control-plane/internal/auth"
)

type fakeResolver struct{}

func (fakeResolver) ResolveToken(context.Context, string) (auth.TokenIdentity, error) {
	return auth.TokenIdentity{UserID: "u1", Role: "admin", TokenID: "t1"}, nil
}

// A token must never be able to mint further tokens.
func TestCreateRefusesTokenAuth(t *testing.T) {
	app := fiber.New()
	authed := app.Group("", auth.RequireAuthOrToken([]byte("0123456789abcdef0123"), nil, nil, fakeResolver{}))
	authed.Post("/api-tokens", requireSession, func(c fiber.Ctx) error { return c.SendStatus(201) })

	req := httptest.NewRequest(http.MethodPost, "/api-tokens", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Authorization", "Bearer ccpat_anything")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d want 403", resp.StatusCode)
	}
}
