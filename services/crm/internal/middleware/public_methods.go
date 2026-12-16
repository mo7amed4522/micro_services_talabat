package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The crm service has no public RPCs. Every CRM RPC requires a valid token plus
// a Casbin permission.
func PublicMethods() []string {
	return nil
}
