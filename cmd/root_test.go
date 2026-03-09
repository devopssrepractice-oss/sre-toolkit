package cmd

import (
	"testing"
)

// =============================================================================
// Root command structure
// =============================================================================

func TestRootCmd_HasSubCommands(t *testing.T) {
	names := map[string]bool{}
	for _, c := range rootCmd.Commands() {
		names[c.Name()] = true
	}

	expected := []string{"slo", "budget", "runbook", "incident", "toil", "version", "init"}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("missing subcommand %q in root", name)
		}
	}
}

func TestRootCmd_PersistentFlags(t *testing.T) {
	flags := rootCmd.PersistentFlags()

	if f := flags.Lookup("config"); f == nil {
		t.Error("missing --config flag")
	}
	if f := flags.Lookup("output"); f == nil {
		t.Error("missing --output flag")
	}
	if f := flags.Lookup("verbose"); f == nil {
		t.Error("missing --verbose flag")
	}
}

// =============================================================================
// Version command
// =============================================================================

func TestVersionCmd_Exists(t *testing.T) {
	found := false
	for _, c := range rootCmd.Commands() {
		if c.Name() == "version" {
			found = true
			break
		}
	}
	if !found {
		t.Error("version command not registered")
	}
}

func TestVersionCmd_Execute(t *testing.T) {
	// Execute the version command — it prints to stdout, should not error
	rootCmd.SetArgs([]string{"version"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("version command failed: %v", err)
	}
}
