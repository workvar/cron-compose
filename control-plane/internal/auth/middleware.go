package auth

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
)

const cookieName = "cc_session"

// roleRank assigns a numeric rank so RequireRole can do >= comparisons.
var roleRank = map[string]int{
	"viewer":   1,
	"operator": 2,
	"admin":    3,
	"owner":    4,
}

type ctxKey string

const (
	ctxUserID ctxKey = "user_id"
	ctxRole   ctxKey = "role"
)

func clearSession(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HTTPOnly: true,
		SameSite: "Lax",
	})
}

// issueSession writes the cc_session cookie the same way password login does,
// then returns the user as JSON.
func issueSession(c fiber.Ctx, secret []byte, u User, ttl time.Duration) error {
	exp := time.Now().Add(ttl)
	c.Cookie(&fiber.Cookie{
		Name:     cookieName,
		Value:    SignSession(secret, Session{UserID: u.ID, ExpiresAt: exp}),
		Path:     "/",
		Expires:  exp,
		HTTPOnly: true,
		Secure:   false, // dev only; set true behind TLS
		SameSite: "Lax",
	})
	return c.JSON(u)
}

func unauthenticated(c fiber.Ctx, message string) error {
	clearSession(c)
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": fiber.Map{"code": "unauthenticated", "message": message},
	})
}

// RequireAuth verifies the session cookie and attaches user_id + role into Locals.
// Unauthenticated requests get 401 and the stale cookie is cleared so the next
// visit can reach /login.
func RequireAuth(secret []byte, store *Store, log *slog.Logger) fiber.Handler {
	return RequireAuthOrToken(secret, store, log, nil)
}

// RequireAuthOrToken is RequireAuth that also accepts a personal access token as
// `Authorization: Bearer ccpat_…`. tokens may be nil to accept sessions only.
func RequireAuthOrToken(secret []byte, store *Store, log *slog.Logger, tokens TokenResolver) fiber.Handler {
	return func(c fiber.Ctx) error {
		if raw, ok := bearerPAT(c); ok && tokens != nil {
			return authenticateToken(c, tokens, raw, true)
		}
		cookie := c.Cookies(cookieName)
		if cookie == "" {
			return unauthenticated(c, "missing session")
		}
		sess, err := ParseSession(secret, cookie)
		if err != nil {
			return unauthenticated(c, err.Error())
		}
		u, err := store.GetByID(c.Context(), sess.UserID)
		if err != nil {
			if log != nil && !errors.Is(err, ErrNotFound) {
				log.Warn("session user lookup failed", "user_id", sess.UserID, "err", err)
			}
			return unauthenticated(c, "unknown user")
		}
		AttachIdentity(c, u.ID, u.Role)
		return c.Next()
	}
}

// AttachIdentity stores user id and role on the request. RequireAuth calls this
// after validating a session; tests use it to skip cookie parsing.
func AttachIdentity(c fiber.Ctx, userID, role string) {
	c.Locals(ctxUserID, userID)
	c.Locals(ctxRole, role)
}

// RequireRole gates a route by minimum role rank. Use after RequireAuth.
func RequireRole(min string) fiber.Handler {
	wantRank := roleRank[min]
	return func(c fiber.Ctx) error {
		gotRank := roleRank[currentRole(c)]
		if gotRank < wantRank {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": fiber.Map{"code": "forbidden", "message": "insufficient role"},
			})
		}
		return c.Next()
	}
}

// OptionalAuth attaches user_id + role when a valid session cookie is present, and
// otherwise continues. Used on routes that accept either a session or a bearer token.
func OptionalAuth(secret []byte, store *Store, log *slog.Logger) fiber.Handler {
	return OptionalAuthOrToken(secret, store, log, nil)
}

// OptionalAuthOrToken is OptionalAuth that also accepts a personal access token.
// An invalid token is ignored here, like an invalid cookie, so the route's own
// bearer handling (e.g. ccdep_ deploy tokens) still gets a chance.
func OptionalAuthOrToken(secret []byte, store *Store, log *slog.Logger, tokens TokenResolver) fiber.Handler {
	return func(c fiber.Ctx) error {
		if raw, ok := bearerPAT(c); ok && tokens != nil {
			return authenticateToken(c, tokens, raw, false)
		}
		cookie := c.Cookies(cookieName)
		if cookie == "" {
			return c.Next()
		}
		sess, err := ParseSession(secret, cookie)
		if err != nil {
			return c.Next()
		}
		u, err := store.GetByID(c.Context(), sess.UserID)
		if err != nil {
			return c.Next()
		}
		AttachIdentity(c, u.ID, u.Role)
		return c.Next()
	}
}

// CurrentUserID returns the authenticated user_id, or "" if not authenticated.
func CurrentUserID(c fiber.Ctx) string {
	if v, ok := c.Locals(ctxUserID).(string); ok {
		return v
	}
	return ""
}

// CurrentRole returns the authenticated role, or "" if not authenticated.
func CurrentRole(c fiber.Ctx) string { return currentRole(c) }

// HasMinRole reports whether the caller meets a role rank (false when unauthenticated).
func HasMinRole(c fiber.Ctx, min string) bool {
	return roleRank[currentRole(c)] >= roleRank[min]
}

func currentRole(c fiber.Ctx) string {
	if v, ok := c.Locals(ctxRole).(string); ok {
		return v
	}
	return ""
}
