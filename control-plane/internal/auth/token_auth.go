package auth

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// patPrefix matches apitokens.Prefix. Duplicated here so auth does not import the
// package that implements TokenResolver.
const patPrefix = "ccpat_"

const (
	ctxViaToken ctxKey = "via_token"
	ctxTokenID  ctxKey = "token_id"
)

// TokenIdentity is who a personal access token acts as. Role is already capped at
// the lower of the owner's live role and the token's own role.
type TokenIdentity struct {
	UserID  string
	Role    string
	TokenID string
}

// TokenResolver maps a presented personal access token to an identity.
type TokenResolver interface {
	ResolveToken(ctx context.Context, raw string) (TokenIdentity, error)
}

// bearerPAT returns the bearer value when it is a personal access token.
func bearerPAT(c fiber.Ctx) (string, bool) {
	h := c.Get("Authorization")
	if len(h) < 7 || !strings.EqualFold(h[:7], "Bearer ") {
		return "", false
	}
	raw := strings.TrimSpace(h[7:])
	return raw, strings.HasPrefix(raw, patPrefix)
}

// authenticateToken attaches the token's identity. When required is false a bad
// token is ignored and the request continues anonymously.
func authenticateToken(c fiber.Ctx, tokens TokenResolver, raw string, required bool) error {
	id, err := tokens.ResolveToken(c.Context(), raw)
	if err != nil {
		if !required {
			return c.Next()
		}
		c.Set("WWW-Authenticate", `Bearer realm="croncompose", error="invalid_token"`)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": fiber.Map{"code": "unauthenticated", "message": "invalid or expired api token"},
		})
	}
	AttachIdentity(c, id.UserID, id.Role)
	c.Locals(ctxViaToken, true)
	c.Locals(ctxTokenID, id.TokenID)
	return c.Next()
}

// ViaToken reports whether the request was authenticated by a personal access token
// rather than a browser session.
func ViaToken(c fiber.Ctx) bool {
	v, _ := c.Locals(ctxViaToken).(bool)
	return v
}

// CurrentTokenID returns the id of the token that authenticated the request, or "".
func CurrentTokenID(c fiber.Ctx) string {
	v, _ := c.Locals(ctxTokenID).(string)
	return v
}
