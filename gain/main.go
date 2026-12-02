package main

import (
	"errors"
	"fmt"
	"os"

	"gain/cmd"
)

func main() {
	if err := cmd.RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(errorExitCode(err))
	}
}

func errorExitCode(err error) int {
	var usageErr *cmd.EQUsageError
	if errors.As(err, &usageErr) {
		return usageErr.ExitCode()
	}
	return 1
}
