# vaxbook

## Documentation language

- Engineering docs are written in **English**, and the English file is the source of truth. This covers the SAD, ADRs, glossary, research notes, READMEs, code comments and issues.
- A doc that also needs a Vietnamese version gets a separate `<name>.vi.md` file next to it, as a reference copy. If the two disagree, the English file wins. Today only `docs/feature-spec-mvp.vi.md` exists.
- Product UI is Vietnamese-only. Inside English docs, quote UI and email strings in Vietnamese exactly as users see them, followed by an English gloss.
- Never commit personal identifiers: the operator's domain, server IPs, host paths, usernames or the names of other projects. In docs, use placeholders such as `<operator-domain>`, `<stacks-dir>` and `<proxy-network>`. Real values live only in deployment `.env` files, which are never committed.

## Backend checks

Run `go tool -modfile=tools/go.mod task gen:check lint test` (works without Task installed; `task test` also finds the Docker socket). Commands and setup: README › Backend development. Review rules: `CODING_STANDARDS.md`.

## Owner decisions

When a ticket leaves a choice to the owner (a Default, a numbered Q, a Vietnamese UI string, a wording check), decide it yourself first. Rank the options by these tests, in order:

1. **Correct:** P1 holds (no shown date that a rule rejects; unknown is never less safe than known), and the spec, the SAD and the engine agree.
2. **Cheap:** the least work to build now.
3. **Maintainable:** the least to keep in sync later. Prefer what the merged engine already does over a change to it. Prefer one rule or one string over variants a client must pick by copying engine logic.
4. **Contained:** it opens no new problem.

Settle the choice with evidence: the SAD, the code, a test, or a probe on a scratch copy. Record it as the next free Q number together with that evidence. List it under "Decisions taken here" in the PR, so the owner can overrule it in review. An overruled Default becomes its own issue.

Ask the owner only about what no evidence can settle: product policy, and clinical or legal claims.

## Agent skills

### Issue tracker

Issues live in GitHub Issues on `fugo101/vaxbook` (public), via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`, applied as GitHub labels. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
