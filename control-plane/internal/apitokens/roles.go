package apitokens

// rank mirrors auth's role ordering for the roles a token may carry.
var rank = map[string]int{"viewer": 1, "operator": 2, "admin": 3, "owner": 4}

// validTokenRole is the set a caller may request. Owner is never delegated to a token.
func validTokenRole(r string) bool { return r == "viewer" || r == "operator" || r == "admin" }

// effectiveRole is the lower of the user's live role and the token's cap, so a
// demoted user's old tokens lose power immediately.
func effectiveRole(userRole, tokenRole string) string {
	if rank[tokenRole] < rank[userRole] {
		return tokenRole
	}
	return userRole
}

// canGrant reports whether a user with role holder may mint a token with role want.
func canGrant(holder, want string) bool { return rank[want] <= rank[holder] }
