package authorization

import (
	"strings"
	"unicode"

	"github.com/casbin/casbin/v2/model"
)

type Action string

const (
	ActionCreate Action = "create"
	ActionRead   Action = "read"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

type Permission struct {
	Resource string
	Action   Action
}

func ResolveGRPC(fullMethod string) (Permission, bool) {
	parts := strings.Split(strings.Trim(fullMethod, "/"), "/")
	if len(parts) != 2 {
		return Permission{}, false
	}
	serviceParts := strings.Split(parts[0], ".")
	if len(serviceParts) < 4 || serviceParts[0] != "talabat" || serviceParts[2] != "v1" {
		return Permission{}, false
	}
	resource := serviceParts[1]
	serviceName := serviceParts[len(serviceParts)-1]
	method := parts[1]
	if !strings.HasSuffix(serviceName, "Service") || method == "" {
		return Permission{}, false
	}
	action, ok := actionFromMethod(method)
	if !ok {
		return Permission{}, false
	}
	return Permission{Resource: resource, Action: action}, true
}

func DefaultModel() (model.Model, error) {
	return model.NewModelFromString(`
[request_definition]
r = sub, obj, act
[policy_definition]
p = sub, obj, act
[role_definition]
g = _, _
[policy_effect]
e = some(where (p_eft == allow))
[matchers]
m = (r.sub == p.sub || g(r.sub, p.sub)) && r.obj == p.obj && r.act == p.act
`)
}

func IsMutation(action Action) bool {
	return action == ActionCreate || action == ActionUpdate || action == ActionDelete
}

func ResolveHTTP(method, route, resourceOverride string) (Permission, bool) {
	resource := strings.Trim(strings.TrimSpace(resourceOverride), "/")
	if resource == "" {
		parts := strings.Split(strings.Trim(route, "/"), "/")
		for _, part := range parts {
			if part != "" && !strings.HasPrefix(part, ":") && part != "api" && part != "v1" {
				resource = singularResource(part)
				break
			}
		}
	}
	if resource == "" {
		return Permission{}, false
	}
	var action Action
	switch strings.ToUpper(method) {
	case "POST":
		action = ActionCreate
	case "GET", "HEAD":
		action = ActionRead
	case "PUT", "PATCH":
		action = ActionUpdate
	case "DELETE":
		action = ActionDelete
	default:
		return Permission{}, false
	}
	return Permission{Resource: strings.ToLower(resource), Action: action}, true
}

func actionFromMethod(method string) (Action, bool) {
	switch {
	case strings.HasPrefix(method, "Create"):
		return ActionCreate, true
	case strings.HasPrefix(method, "Update"):
		return ActionUpdate, true
	case strings.HasPrefix(method, "Delete"):
		return ActionDelete, true
	case strings.HasPrefix(method, "Get"),
		strings.HasPrefix(method, "List"),
		strings.HasPrefix(method, "Search"),
		strings.HasPrefix(method, "Find"):
		return ActionRead, true
	default:
		return "", false
	}
}

func singularResource(resource string) string {
	resource = strings.ToLower(resource)
	switch {
	case strings.HasSuffix(resource, "ies") && len(resource) > 3:
		return resource[:len(resource)-3] + "y"
	case strings.HasSuffix(resource, "s") && !strings.HasSuffix(resource, "ss"):
		return strings.TrimSuffix(resource, "s")
	default:
		return strings.Map(func(r rune) rune {
			return unicode.ToLower(r)
		}, resource)
	}
}
