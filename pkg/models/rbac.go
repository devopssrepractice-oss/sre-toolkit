package models

// Role represents an RBAC role with a set of permissions.
type Role struct {
	Name        string   `json:"name" yaml:"name"`
	Permissions []string `json:"permissions" yaml:"permissions"`
}

// Permission constants for toolkit operations.
const (
	PermIncidentCreate  = "incident:create"
	PermIncidentUpdate  = "incident:update"
	PermIncidentResolve = "incident:resolve"
	PermIncidentView    = "incident:view"
	PermIncidentDelete  = "incident:delete"

	PermSLORead   = "slo:read"
	PermSLOWrite  = "slo:write"
	PermSLODelete = "slo:delete"

	PermRunbookExecute = "runbook:execute"
	PermRunbookRead    = "runbook:read"
	PermRunbookWrite   = "runbook:write"

	PermBudgetRead  = "budget:read"
	PermBudgetWrite = "budget:write"

	PermCloudRead = "cloud:read"

	PermToilRead  = "toil:read"
	PermToilWrite = "toil:write"

	PermConfigWrite = "config:write"
	PermAdminAll    = "admin:*"
)

// DefaultRoles returns the built-in role definitions.
func DefaultRoles() []Role {
	return []Role{
		{
			Name: "admin",
			Permissions: []string{PermAdminAll},
		},
		{
			Name: "operator",
			Permissions: []string{
				PermIncidentCreate, PermIncidentUpdate, PermIncidentResolve, PermIncidentView,
				PermSLORead, PermSLOWrite,
				PermRunbookExecute, PermRunbookRead,
				PermBudgetRead, PermBudgetWrite,
				PermCloudRead,
				PermToilRead, PermToilWrite,
			},
		},
		{
			Name: "viewer",
			Permissions: []string{
				PermIncidentView,
				PermSLORead,
				PermRunbookRead,
				PermBudgetRead,
				PermCloudRead,
				PermToilRead,
			},
		},
	}
}
