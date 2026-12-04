# Agent instructions

## Build and test: use Haiku subagents

Always delegate build and test tasks to a subagent running the Haiku model
(`model: "haiku"`) to keep inference cost low. Do not run them on the main model.

Always follow the README.md for up to date build/test instructions.

The subagent should run the command and report pass/fail with any error output.
