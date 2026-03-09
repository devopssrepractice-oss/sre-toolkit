package cli

import (
	"fmt"

	"github.com/devopssrepractice/sre-toolkit/internal/rbac"
)

// Shared CLI state accessible by all sub-commands without import cycles.

var (
	outputFmt string = "table"
	verbose   bool
	logFormat string = "text"
	actor     string
	enforcer  *rbac.Enforcer
)

func SetOutputFormat(f string) { outputFmt = f }
func GetOutputFormat() string  { return outputFmt }

func SetVerbose(v bool) { verbose = v }
func IsVerbose() bool   { return verbose }

func SetLogFormat(f string) { logFormat = f }
func GetLogFormat() string  { return logFormat }
func IsJSONLog() bool       { return logFormat == "json" }

func SetActor(a string)        { actor = a }
func GetActor() string         { return actor }
func SetEnforcer(e *rbac.Enforcer) { enforcer = e }
func GetEnforcer() *rbac.Enforcer  { return enforcer }

// RequirePermission checks if the current actor has the given permission.
// Returns nil when RBAC is disabled, no actor is set, or the actor is authorized.
func RequirePermission(permission string) error {
	if enforcer == nil || !enforcer.IsEnabled() {
		return nil
	}
	if actor == "" {
		return nil
	}
	if err := enforcer.Check(actor, permission); err != nil {
		return fmt.Errorf("access denied: actor %q lacks permission %q", actor, permission)
	}
	return nil
}
