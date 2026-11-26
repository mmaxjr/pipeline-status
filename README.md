# pipeline-status

Small CLI for checking recent GitHub Actions workflow runs through `gh`.

```text
go run . --repo owner/project
go run . --repo owner/project --workflow ci.yml --limit 5
```

Authenticate with `gh auth login` before using the command.
