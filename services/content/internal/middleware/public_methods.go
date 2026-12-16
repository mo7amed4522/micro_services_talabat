package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The content service has no public RPCs. Every content RPC requires a valid token plus
// a Casbin permission.
func PublicMethods() []string {
	return nil
}
