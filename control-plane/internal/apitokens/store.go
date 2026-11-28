package apitokens

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croncompose/croncompose/control-plane/internal/auth"
	"github.com/croncompose/croncompose/control-plane/internal/ids"
)

// ErrNotFound is returned when a token id doesn't exist for the caller.
var ErrNotFound = errors.New("api token not found")

// ErrInvalid is returned when a presented token is unknown or expired.
var ErrInvalid = errors.New("invalid or expired api token")

// touchEvery throttles last_used_at writes so a chatty MCP client doesn't turn
// every request into a row update.
const touchEvery = time.Minute

// Store wraps the api_tokens table.
type Store struct{ pool *pgxpool.Pool }

// NewStore wires a Store.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const selectCols = `id, name, prefix, role, expires_at, last_used_at, created_at`

func scanToken(row pgx.Row) (Token, error) {
	var t Token
	err := row.Scan(&t.ID, &t.Name, &t.Prefix, &t.Role, &t.ExpiresAt, &t.LastUsedAt, &t.CreatedAt)
	return t, err
}

// List returns the user's tokens, newest first, without secrets.
func (s *Store) List(ctx context.Context, userID string) ([]Token, error) {
	rows, err := s.pool.Query(ctx, `select `+selectCols+` from api_tokens
		where user_id = $1 order by created_at desc`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Token{}
	for rows.Next() {
		t, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Create mints a token for userID. The plaintext is only available on the result.
func (s *Store) Create(ctx context.Context, userID, name, role string, expiresAt *time.Time) (Created, error) {
	plain, err := generate()
	if err != nil {
		return Created{}, err
	}
	row := s.pool.QueryRow(ctx, `
		insert into api_tokens (id, user_id, name, token_hash, prefix, role, expires_at)
		values ($1, $2, $3, $4, $5, $6, $7)
		returning `+selectCols,
		ids.New(), userID, name, hash(plain), displayPrefix(plain), role, expiresAt)
	t, err := scanToken(row)
	if err != nil {
		return Created{}, err
	}
	return Created{Token: t, Plaintext: plain}, nil
}

// Delete revokes one of the user's tokens.
func (s *Store) Delete(ctx context.Context, userID, id string) error {
	tag, err := s.pool.Exec(ctx, `delete from api_tokens where id = $1 and user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ResolveToken implements auth.TokenResolver: it maps a presented plaintext to its
// owner and the role the request should run with.
func (s *Store) ResolveToken(ctx context.Context, raw string) (auth.TokenIdentity, error) {
	if !IsPAT(raw) {
		return auth.TokenIdentity{}, ErrInvalid
	}
	var (
		id, userID, tokenRole, userRole string
		expiresAt                       *time.Time
	)
	err := s.pool.QueryRow(ctx, `
		select t.id, t.user_id, t.role, t.expires_at, u.role
		from api_tokens t join users u on u.id = t.user_id
		where t.token_hash = $1`, hash(raw)).Scan(&id, &userID, &tokenRole, &expiresAt, &userRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.TokenIdentity{}, ErrInvalid
	}
	if err != nil {
		return auth.TokenIdentity{}, err
	}
	if expiresAt != nil && time.Now().After(*expiresAt) {
		return auth.TokenIdentity{}, ErrInvalid
	}
	_, _ = s.pool.Exec(ctx, `update api_tokens set last_used_at = now()
		where id = $1 and (last_used_at is null or last_used_at < now() - $2::interval)`,
		id, touchEvery.String())
	return auth.TokenIdentity{
		UserID:  userID,
		Role:    effectiveRole(userRole, tokenRole),
		TokenID: id,
	}, nil
}
