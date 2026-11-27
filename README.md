# pipeline-status

Small CLI for checking recent GitHub Actions workflow runs through `gh`.

```text
go run . --repo owner/project
go run . --repo owner/project --workflow ci.yml --limit 5
go run . --repo owner/project --workflow ci.yml --json
```

The `--workflow` option limits results to one workflow, and `--json` is useful
for scripts and monitoring integrations.

Authenticate with `gh auth login` before using the command.
