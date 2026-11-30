## Checks

- `scripts/check` is the gate (gofmt, vet, tests); CI and the pre-commit hook run it. Enable the hook once per clone: `git config core.hooksPath .githooks`.
- To check the Remote live on this Mac, use `scripts/drive-remote` (taps, drags, keys, resizes against the real Volume, restored on exit); its header lists the actions.

## Agent skills

### Issue tracker

Issues are tracked in this repo's GitHub Issues via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default canonical labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one root `GLOSSARY.md` plus `docs/adr/`. See `docs/agents/domain.md`.
