-- Personal access tokens for the REST API and the MCP endpoint (/api/v1/mcp).
-- The api_tokens table shipped in 0001 but was never wired up. This adds what the
-- token flow needs: a short display prefix, a role cap, and an optional expiry.
-- Only the SHA-256 of the token is stored; the plaintext is shown once at creation.

begin;

alter table api_tokens add column if not exists prefix     text not null default '';
alter table api_tokens add column if not exists role       text not null default 'viewer';
alter table api_tokens add column if not exists expires_at timestamptz;

create unique index if not exists api_tokens_token_hash_idx on api_tokens (token_hash);
create index if not exists api_tokens_user_idx on api_tokens (user_id, created_at desc);

commit;
