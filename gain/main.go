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
	if usageErr, ok := errors.AsType[*cmd.EQUsageError](err); ok {
		return usageErr.ExitCode()
	}
	return 1
}
