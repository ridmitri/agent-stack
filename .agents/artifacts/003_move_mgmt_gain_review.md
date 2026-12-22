# Review: `003_move_mgmt_gain`

## Finding

- **Location:** `tools/agent-stack/gain/main.go:19`
- **Issue:** `errorExitCode` recognizes only `*cmd.EQUsageError`, so process exit behavior is coupled to the `eq` command. A future command that reports invalid usage with a different error type will fall through to status 1; making it exit with status 2 would require reusing this EQ-specific type or adding another command-specific check here.
- **Recommendation:** Use a command-agnostic usage error type or an error interface that exposes `ExitCode() int`, and have `main` inspect that general contract. Then new commands can report usage failures without adding command-specific cases to `main`.
