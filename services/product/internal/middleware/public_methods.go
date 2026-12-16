package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The product service has no public RPCs. Every product RPC requires a valid token plus
// a Casbin permission.
func PublicMethods() []string {
	return nil
}
