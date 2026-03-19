package rbac

import (
	"fmt"
	"strings"

	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
)

// Enforcer evaluates RBAC policies against actor roles.
type Enforcer struct {
	enabled bool
	roles   map[string]models.Role
	actors  map[string]string // actor name -> role name
}

// NewEnforcer creates an RBAC enforcer from configuration.
func NewEnforcer(enabled bool, roles []models.Role) *Enforcer {
	e := &Enforcer{
		enabled: enabled,
		roles:   make(map[string]models.Role),
		actors:  make(map[string]string),
	}

	// Load default roles first
	for _, r := range models.DefaultRoles() {
		e.roles[r.Name] = r
	}
	// Override with configured roles
	for _, r := range roles {
		e.roles[r.Name] = r
	}

	return e
}

// AssignRole assigns a role to an actor.
func (e *Enforcer) AssignRole(actor, roleName string) error {
	if _, ok := e.roles[roleName]; !ok {
		return fmt.Errorf("unknown role: %q", roleName)
	}
	e.actors[actor] = roleName
	return nil
}

// Check returns nil if the actor has the required permission, or an error.
func (e *Enforcer) Check(actor, permission string) error {
	if !e.enabled {
		return nil
	}

	roleName, ok := e.actors[actor]
	if !ok {
		return fmt.Errorf("access denied: actor %q has no assigned role", actor)
	}

	role, ok := e.roles[roleName]
	if !ok {
		return fmt.Errorf("access denied: role %q not found", roleName)
	}

	for _, p := range role.Permissions {
		if p == models.PermAdminAll {
			return nil
		}
		if p == permission {
			return nil
		}
		// Support wildcard matching: "incident:*" matches "incident:create"
		if strings.HasSuffix(p, ":*") {
			prefix := strings.TrimSuffix(p, "*")
			if strings.HasPrefix(permission, prefix) {
				return nil
			}
		}
	}

	return fmt.Errorf("access denied: role %q lacks permission %q", roleName, permission)
}

// IsEnabled returns whether RBAC enforcement is active.
func (e *Enforcer) IsEnabled() bool {
	return e.enabled
}

// ListRoles returns all configured roles.
func (e *Enforcer) ListRoles() []models.Role {
	roles := make([]models.Role, 0, len(e.roles))
	for _, r := range e.roles {
		roles = append(roles, r)
	}
	return roles
}
