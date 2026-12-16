package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The vendor service has no public RPCs. Every vendor RPC requires a valid
// token plus a Casbin permission, and vendor principals are limited to their
// own records in the service layer.
func PublicMethods() []string {
	return nil
}
