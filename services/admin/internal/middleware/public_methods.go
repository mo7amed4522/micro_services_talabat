package middleware

// PublicMethods returns the exact RPC methods that do not require a JWT.
// The admin service has no public RPCs. Authentication is issued by the auth
// service and every admin RPC requires a valid token plus a Casbin permission.
func PublicMethods() []string {
	return nil
}
