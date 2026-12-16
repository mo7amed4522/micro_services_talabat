package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The customer service has no public RPCs. Every customer RPC requires a valid
// token plus a Casbin permission, and customer principals are limited to their
// own records in the service layer.
func PublicMethods() []string {
	return nil
}
