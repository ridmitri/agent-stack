package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestRootCommandIsHelpFirstGainCommand(t *testing.T) {
	if RootCmd.Name() != "gain" {
		t.Fatalf("root command name = %q, want gain", RootCmd.Name())
	}
	if !RootCmd.CompletionOptions.DisableDefaultCmd {
		t.Fatal("default completion command is enabled")
	}
	if RootCmd.PersistentFlags().NFlag() != 0 {
		t.Fatalf("unexpected root flags: %v", RootCmd.PersistentFlags())
	}
}

func TestRootRegistersCommandsDirectlyAndNoInheritedCommands(t *testing.T) {
	for _, name := range []string{"frontmatter", "eq", "config"} {
		command, _, err := RootCmd.Find([]string{name})
		if err != nil {
			t.Fatalf("find %s command: %v", name, err)
		}
		if command == RootCmd || command.Name() != name {
			t.Fatalf("%s resolves to %q, want direct command", name, command.CommandPath())
		}
		if command.Parent() != RootCmd {
			t.Fatalf("%s parent = %v, want root", name, command.Parent())
		}
	}

	for _, name := range []string{"fronmatter", "create", "update", "gitlab", "builderd"} {
		command, _, findErr := RootCmd.Find([]string{name})
		if findErr == nil && command != RootCmd {
			t.Errorf("unexpected command %q resolves to %q", name, command.CommandPath())
		}
	}
	for _, command := range RootCmd.Commands() {
		if command.Name() != "frontmatter" && command.Name() != "eq" && command.Name() != "config" && command.Name() != "help" {
			t.Errorf("unexpected top-level command %q", command.Name())
		}
	}
}

func TestRootCommandRegistersHelpParent(t *testing.T) {
	root := &cobra.Command{Use: "gain"}
	parent := RootCommand("tools", root)
	if parent.Parent() != root {
		t.Fatal("parent command was not registered")
	}
}
