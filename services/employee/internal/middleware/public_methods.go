package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The employee service has no public RPCs. Every employee RPC requires a valid
// token plus a Casbin permission, and employee principals are limited to their
// own records in the service layer.
func PublicMethods() []string {
	return nil
}
