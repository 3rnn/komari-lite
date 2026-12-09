# komari-lite agent rules

komari-lite is a monitoring-only fork of Komari: a Go panel (`backend/`), a React admin UI
(`frontend/`), a monitoring-only Go Agent (`agent/`), and native systemd deploy tooling (`deploy/`).
The current goal is a thorough reduction: fewer features, fewer files, fewer paths, same trust.

This file is the most expensive and least reliable way to steer an agent. Keep it short.
When a rule here can become an API, a check, or a test, do that instead and delete the rule.

## Trust order

Spend effort from the top down. Each layer is cheaper per change than the one below it.

1. **Codebase**: delete, restructure, or redesign the API so the mistake cannot be written.
2. **Static checks**: `go vet`, Go tests, ESLint, TypeScript, `scripts/guardrails.sh`, CI.
3. **Verification**: run the real app and show evidence for the feature you touched (`docs/feature-map.md`).
4. **Prose**: this file and `.claude/agents/`. Only for decisions that still need judgment.
5. **Human review**: the last resort, not the plan.

## Code is memory

Every line you leave in the repo is an example the next agent will copy.

- A workaround that survives one change becomes the pattern. Fix the cause or do not merge.
- Do not paper over ordering or render problems with `setTimeout`, `setInterval`,
  `requestAnimationFrame`, sleeps, or retries. `scripts/guardrails.sh` counts these and the count only goes down.
- Do not write comments that justify a choice. Make the code obvious, or encode the rule as a check.
  Allowed: `//go:` and `//nolint` directives, generated-file headers, license headers, links to an external spec.
- Do not create Markdown nobody asked for: no progress logs, reports, plans, or notes files.
  Report in the conversation or the PR description.
- Generated output keeps exactly one copy. When a build emits a new hashed file, the old one is deleted in the same change.
- Directory and file names are context. Put code where its name says what it is.

## When you are corrected

Treat a repeated review correction as a defect in the repo, not in the agent.

1. Add a check that fails on new occurrences: an ESLint rule, a Go test or analyzer, or a metric in
   `scripts/guardrails.sh` with its value in `scripts/guardrails.baseline`.
2. Remove the existing occurrences, or lower the baseline as they go.
3. Only if neither is possible, add one line here.

## Reduction rules

- `docs/feature-map.md` is the keep list. A feature not on it is a deletion candidate.
  Removing a feature from the map is the user's decision.
- Cut a feature whole: its routes, RPC methods, UI pages, i18n keys, tests, config, docs, and dependencies in one change.
  Do not leave stubs, flags, or "kept for compatibility" shims unless a deployed Agent or stored data still needs them.
- One concern per PR. A PR that deletes code must not also add behavior.
- After a cut, `go mod tidy` and npm dependency cleanup happen in the same PR.
- Never lower a guardrail baseline by deleting a check. Never raise a baseline without the user's explicit approval.

## What must not break

These are external contracts. Change them only when the user asks, and say so in the PR.

- The Agent protocol: `/api/clients/*` routes, the WebSocket and v2 RPC message shapes, and the `install.sh`/`install.ps1` flags.
  Agents already deployed in the field cannot be upgraded atomically with the panel.
- Metric meaning, units, aggregation, retention, and sampling intervals.
- The SQLite schema. Migrations are additive and versioned. Never drop or rewrite production tables in a reduction PR.
- Authentication, sessions, 2FA, CSRF/origin checks, and path validation for themes and uploads.
- Release versioning: source tag == panel version == Agent version. Install commands pin a concrete tag, never `latest`.

## Repository facts

- Build order: `frontend` builds the admin UI into `backend/web/public/systemUI/dist`, which the panel embeds.
  The Glass public theme is a prebuilt bundle in `backend/web/public/bundledThemes/Glass`, patched by `frontend/script/*glass*.mjs`.
- The panel needs `CGO_ENABLED=1` for SQLite. The macOS workstation has Go 1.27+ and Node, so frontend,
  backend and Agent checks run locally. `deploy/test_update_komari.py` and `scripts/guardrails.sh` need Linux
  (root, bash 4+) and run in CI.
- All text is English, including the public Glass dashboard; `scripts/guardrails.sh` counts CJK lines.
- Secrets, tokens, hostnames, IPs, and SSH details of real deployments never go into this public repo.

## Checks

Run what covers your change; CI runs all of it.

```bash
bash scripts/guardrails.sh
cd frontend && npm ci && npm run lint && npm test && npm run build
cd backend && CGO_ENABLED=1 go vet ./... && CGO_ENABLED=1 go test ./...
cd agent && go vet ./... && go test ./...
python3 -m unittest discover -s deploy -p 'test_*.py'
```

A green build is not proof that a feature works. For user-visible changes, follow its entry in `docs/feature-map.md`.

## Production

- Production is read-only for agents. Inspect it with read-only commands only.
- Never stop, restart, or redeploy it, and never delete or recreate `/opt/komari`. It holds the live database.
- Production upgrades go only through a tagged release and `update-komari.sh`, run when the user says so.
- No tag, GitHub Release, push to `main`, or force-push without the user's explicit request.
