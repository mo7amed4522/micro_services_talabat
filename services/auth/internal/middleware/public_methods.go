package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// Reasons:
//   - Login: a principal has no token before login.
//   - RefreshToken: an expired access token is replaced using a refresh token.
//   - ValidateToken: other services verify a supplied token; it cannot require
//     a valid token of its own.
//
// No mutation RPC may appear in this list. Wildcards are not allowed.
func PublicMethods() []string {
	return []string{
		"/talabat.auth.v1.AuthService/Login",
		"/talabat.auth.v1.AuthService/RefreshToken",
		"/talabat.auth.v1.AuthService/ValidateToken",
	}
}
