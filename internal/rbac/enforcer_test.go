package rbac

import (
	"testing"

	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
)

func TestEnforcer_Disabled(t *testing.T) {
	e := NewEnforcer(false, nil)
	if err := e.Check("anyone", "incident:create"); err != nil {
		t.Errorf("disabled enforcer should allow all: %v", err)
	}
}

func TestEnforcer_AdminAll(t *testing.T) {
	e := NewEnforcer(true, nil)
	_ = e.AssignRole("alice", "admin")

	if err := e.Check("alice", "incident:create"); err != nil {
		t.Errorf("admin should have all permissions: %v", err)
	}
	if err := e.Check("alice", "config:write"); err != nil {
		t.Errorf("admin should have all permissions: %v", err)
	}
}

func TestEnforcer_ViewerDenied(t *testing.T) {
	e := NewEnforcer(true, nil)
	_ = e.AssignRole("bob", "viewer")

	if err := e.Check("bob", models.PermIncidentView); err != nil {
		t.Errorf("viewer should have view permission: %v", err)
	}
	if err := e.Check("bob", models.PermIncidentCreate); err == nil {
		t.Error("viewer should not have create permission")
	}
}

func TestEnforcer_NoRole(t *testing.T) {
	e := NewEnforcer(true, nil)
	if err := e.Check("unknown", "incident:view"); err == nil {
		t.Error("unassigned actor should be denied")
	}
}

func TestEnforcer_CustomRole(t *testing.T) {
	custom := []models.Role{
		{Name: "oncall", Permissions: []string{"incident:*"}},
	}
	e := NewEnforcer(true, custom)
	_ = e.AssignRole("carol", "oncall")

	if err := e.Check("carol", "incident:create"); err != nil {
		t.Errorf("oncall wildcard should match incident:create: %v", err)
	}
	if err := e.Check("carol", "slo:read"); err == nil {
		t.Error("oncall should not have slo:read")
	}
}

func TestEnforcer_UnknownRole(t *testing.T) {
	e := NewEnforcer(true, nil)
	if err := e.AssignRole("dan", "nonexistent"); err == nil {
		t.Error("assigning unknown role should fail")
	}
}
