# PR Workflow

## Commit Conventions

Format: `<type>(<scope>): <description>`

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`

### Examples

```
feat(classifier): add Zed and Cursor to dev process patterns
fix(scanner): handle lsof exit code 1 as empty result
docs(readme): add quick start instructions
refactor(ui): extract tree view rendering to separate function
chore(deps): bump bubbletea to v1.3.10
```

**Scopes** map to packages or areas: `scanner`, `classifier`, `manager`, `config`, `ui`, `cmd`, `docs`, `deps`, `ci`.

## Branch Naming

Format: `<type>/<short-kebab-description>`

### Examples

```
feat/tree-view-expand-collapse
fix/lsof-empty-result-crash
chore/add-golangci-lint
```

## PR Checklist

- [ ] Code follows project guidelines (see [Coding Guidelines](coding-guidelines.md))
- [ ] Package boundaries respected — no upward imports
- [ ] New keybindings registered in `keys.go` and shown in footer
- [ ] New classifier patterns added to `internal/classifier/classifier.go`, not inline
- [ ] Tests added/updated (see [Testing](testing.md))
- [ ] `go vet ./...` passes
- [ ] `go fmt ./...` applied
- [ ] CHANGELOG.md updated for user-facing changes

## Review Process

- Prefer small, focused PRs — one concern per PR.
- Self-review against the checklist before requesting review.
- For TUI changes, include a screenshot or screen recording in the PR description.
