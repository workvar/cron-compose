package apitokens

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/croncompose/croncompose/control-plane/internal/audit"
	"github.com/croncompose/croncompose/control-plane/internal/auth"
)

// maxNameLen keeps token labels readable in the UI and audit log.
const maxNameLen = 80

// maxExpiryDays caps how far out an expiry may be set (5 years).
const maxExpiryDays = 365 * 5

type handler struct {
	log   *slog.Logger
	store *Store
	audit audit.Writer
}

// Register attaches /api-tokens routes. Any signed-in role may manage its own tokens.
func Register(r fiber.Router, log *slog.Logger, store *Store, writer audit.Writer) {
	h := &handler{log: log, store: store, audit: writer}
	r.Get("/api-tokens", h.list)
	r.Post("/api-tokens", requireSession, h.create)
	r.Delete("/api-tokens/:id", h.delete)
}

// requireSession stops a token from minting more tokens, which would let a leaked
// token outlive its own revocation.
func requireSession(c fiber.Ctx) error {
	if auth.ViaToken(c) {
		return jsonError(c, fiber.StatusForbidden, "session_required",
			errors.New("sign in to the UI to create api tokens"))
	}
	return c.Next()
}

func (h *handler) list(c fiber.Ctx) error {
	items, err := h.store.List(c.Context(), auth.CurrentUserID(c))
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "list_failed", err)
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *handler) create(c fiber.Ctx) error {
	var in CreateInput
	if err := c.Bind().Body(&in); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "bad_request", err)
	}
	name, role, expiresAt, err := validate(in, auth.CurrentRole(c))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid", err)
	}
	created, err := h.store.Create(c.Context(), auth.CurrentUserID(c), name, role, expiresAt)
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "create_failed", err)
	}
	h.audit.Write(c.Context(), auth.CurrentUserID(c), "api_token.create", "api_token", created.ID,
		map[string]any{"name": name, "role": role, "prefix": created.Prefix})
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h *handler) delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.store.Delete(c.Context(), auth.CurrentUserID(c), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return jsonError(c, fiber.StatusNotFound, "not_found", err)
		}
		return jsonError(c, fiber.StatusInternalServerError, "delete_failed", err)
	}
	h.audit.Write(c.Context(), auth.CurrentUserID(c), "api_token.revoke", "api_token", id, nil)
	return c.SendStatus(fiber.StatusNoContent)
}

// validate normalizes a create request against the caller's own role.
func validate(in CreateInput, callerRole string) (string, string, *time.Time, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", "", nil, errors.New("name is required")
	}
	if len(name) > maxNameLen {
		return "", "", nil, errors.New("name is too long")
	}
	role := in.Role
	if role == "" {
		role = "viewer"
	}
	if !validTokenRole(role) {
		return "", "", nil, errors.New("role must be viewer, operator or admin")
	}
	if !canGrant(callerRole, role) {
		return "", "", nil, errors.New("a token cannot have a higher role than your own")
	}
	if in.ExpiresInDays < 0 || in.ExpiresInDays > maxExpiryDays {
		return "", "", nil, errors.New("expires_in_days is out of range")
	}
	if in.ExpiresInDays == 0 {
		return name, role, nil, nil
	}
	exp := time.Now().Add(time.Duration(in.ExpiresInDays) * 24 * time.Hour)
	return name, role, &exp, nil
}

func jsonError(c fiber.Ctx, status int, code string, err error) error {
	return c.Status(status).JSON(fiber.Map{
		"error": fiber.Map{"code": code, "message": err.Error()},
	})
}
