// Package apitokens owns personal access tokens (PATs). A PAT authenticates the
// REST API and the MCP endpoint as its owner, with the owner's role capped at the
// role chosen when the token was created.
package apitokens

import "time"

// Token is the read shape. The plaintext is never stored or returned after creation.
type Token struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Role       string     `json:"role"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Created is returned once by POST /api-tokens and carries the plaintext.
type Created struct {
	Token
	Plaintext string `json:"token"`
}

// CreateInput is the body of POST /api-tokens.
type CreateInput struct {
	Name string `json:"name"`
	// Role caps what the token can do: viewer | operator | admin. Defaults to viewer
	// and may not exceed the creator's own role.
	Role string `json:"role"`
	// ExpiresInDays sets an expiry. 0 means the token never expires.
	ExpiresInDays int `json:"expires_in_days"`
}
