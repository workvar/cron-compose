package apitokens

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/croncompose/croncompose/control-plane/internal/dbmigrate"
	"github.com/croncompose/croncompose/control-plane/internal/ids"
)

// Integration tests: set INTEGRATION_DB_URL to a writable Postgres DSN.

type storeEnv struct {
	ctx    context.Context
	pool   *pgxpool.Pool
	store  *Store
	userID string
}

func newStoreEnv(t *testing.T, role string) *storeEnv {
	t.Helper()
	dsn := os.Getenv("INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("set INTEGRATION_DB_URL to a writable postgres DSN to run this")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := dbmigrate.Apply(ctx, pool, findMigrationsDir(t)); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	userID := ids.New()
	if _, err := pool.Exec(ctx, `insert into users (id, email, name, role, created_at)
		values ($1, $2, 'Token Test', $3, now())`, userID, userID+"@token-test.local", role); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	t.Cleanup(func() {
		c, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_, _ = pool.Exec(c, `delete from api_tokens where user_id = $1`, userID)
		_, _ = pool.Exec(c, `delete from users where id = $1`, userID)
	})
	return &storeEnv{ctx: ctx, pool: pool, store: NewStore(pool), userID: userID}
}

func findMigrationsDir(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(wd, "migrations")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			return candidate
		}
		wd = filepath.Dir(wd)
	}
	t.Fatal("migrations dir not found")
	return ""
}

func TestStoreCreateListResolveDelete(t *testing.T) {
	env := newStoreEnv(t, "operator")
	created, err := env.store.Create(env.ctx, env.userID, "cursor", "operator", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !IsPAT(created.Plaintext) || created.Prefix != displayPrefix(created.Plaintext) {
		t.Fatalf("created=%+v", created)
	}

	list, err := env.store.List(env.ctx, env.userID)
	if err != nil || len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list=%+v err=%v", list, err)
	}

	id, err := env.store.ResolveToken(env.ctx, created.Plaintext)
	if err != nil || id.UserID != env.userID || id.Role != "operator" || id.TokenID != created.ID {
		t.Fatalf("identity=%+v err=%v", id, err)
	}
	var used *time.Time
	_ = env.pool.QueryRow(env.ctx, `select last_used_at from api_tokens where id=$1`, created.ID).Scan(&used)
	if used == nil {
		t.Fatal("last_used_at should be set after resolve")
	}

	if err := env.store.Delete(env.ctx, env.userID, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.store.ResolveToken(env.ctx, created.Plaintext); !errors.Is(err, ErrInvalid) {
		t.Fatalf("revoked token resolved: err=%v", err)
	}
	if err := env.store.Delete(env.ctx, env.userID, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err=%v", err)
	}
}

func TestStoreRejectsExpiredAndUnknown(t *testing.T) {
	env := newStoreEnv(t, "admin")
	past := time.Now().Add(-time.Hour)
	created, err := env.store.Create(env.ctx, env.userID, "old", "viewer", &past)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.store.ResolveToken(env.ctx, created.Plaintext); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expired token err=%v", err)
	}
	if _, err := env.store.ResolveToken(env.ctx, "ccpat_doesnotexist"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown token err=%v", err)
	}
	if _, err := env.store.ResolveToken(env.ctx, "ccdep_x"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("non-PAT err=%v", err)
	}
}

// A demoted user's admin token drops to the user's new role immediately.
func TestStoreCapsRoleAtUsersLiveRole(t *testing.T) {
	env := newStoreEnv(t, "admin")
	created, err := env.store.Create(env.ctx, env.userID, "ci", "admin", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.pool.Exec(env.ctx, `update users set role='viewer' where id=$1`, env.userID); err != nil {
		t.Fatal(err)
	}
	id, err := env.store.ResolveToken(env.ctx, created.Plaintext)
	if err != nil || id.Role != "viewer" {
		t.Fatalf("identity=%+v err=%v", id, err)
	}
}

func TestStoreDeleteIsScopedToOwner(t *testing.T) {
	env := newStoreEnv(t, "admin")
	created, err := env.store.Create(env.ctx, env.userID, "mine", "viewer", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := env.store.Delete(env.ctx, "someone-else", created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-user delete err=%v", err)
	}
}
