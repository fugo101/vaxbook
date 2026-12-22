# Coding standards

Read during review (`/code-review`'s Standards axis). These are judgement calls that no linter can check; mechanical rules live in `.golangci.yml`, `task gen:check` and the tests.

## Security limits survive every state transition

An attempt counter, resend wait, rate limit or lockout must hold across **every** path that changes the state it lives in. For each limit, list the operations that delete, replace or reset its row or key, and check that none of them hands the caller a fresh budget early. A test drives the limit through each of those paths.

_Why:_ the first identity slice deleted an OTP challenge after the 5th wrong guess, which also deleted the 60 s resend wait, so a caller could buy a fresh code and five fresh guesses with no wait at all (fixed in PR #4).

## Timestamps at database precision

A time value that is both written to Postgres and returned by the API comes from the module's clock truncated to microseconds (see `identity.Service.now`). Otherwise the response to a write and a later read of the same field disagree. Test harnesses run a fake clock with a sub-microsecond part so this shows up.

## Logs carry internal UUIDs only

Logs hold internal identifiers, route patterns, statuses and durations, never emails, nicknames, codes, request bodies or raw paths (SAD §9). Treat `err.Error()` and panic values as untrusted: before logging one, make sure it cannot carry request data (for example, a mailer error that quotes the recipient). Extend `TestLogsHoldNoEmailOrCode` when a new flow handles personal data.

## The engine contract grows additively

Rule set snapshots, engine inputs and engine outputs (SAD §5.1) are stored and published: snapshot versions are immutable, and clients validate against `contracts/ruleset.schema.json`. So:

- A member added after S1 is optional (`omitzero`) unless every stored document is migrated in the same change. `TestRequiredMembersAreFrozen` (`contracts/required_test.go`) holds the S1 list of required snapshot and Input members, so a forgotten `omitzero` fails there instead of slipping through with migrated fixtures.
- `null` is never valid. An optional member is omitted; a future three-state value uses an enum, never null.
- A field with neither `omitempty` nor `omitzero` is required. The decoders (`ruleset/contractjson`) and the schema test read this from the struct tag, so the tag is the decision.
- "Additive" protects newer readers of older documents only. The decoders reject unknown members, so an older engine fails closed on a document that uses a newer member, by design: silently ignoring a rule member gives wrong advice. Do not loosen `RejectUnknownMembers` to get forward compatibility; version skew is handled where snapshots are delivered (SAD §5.1).
- A contract migration (a rename or a type change) is its own commit. It changes the Go types, the schema and the fixture and golden files, and no decision logic, so the unchanged engine checks the migrated files byte for byte. One carve-out: a migration that adds an output member may add the code that emits it, and changes no other decoded value (issue #14, `seriesUsed`; SAD §5.7).

_Why:_ the S1 decoders accepted JSON null and missing members, so a truncated snapshot loaded with no assessments, and an input without `doses` showed doses the person already had as overdue (fixed in the S1 contract review).

## Documentation

- Record each spec release in the header version table and summarize it in a new appendix in both language copies. Correct earlier appendix entries in place when needed, preserving their historical context. Apply merged behavior in the normative spec section, update its `.vi.md` copy and record the change in both version tables in the same PR.
- When a comment or doc sentence gives the reason for a rule, cite the doc section by name and number, for example SAD §5.3 step 7 "Brackets above". The name keeps the citation readable when numbering shifts. If the reasoning is only in a discussion, cite the issue or PR (`#N`). Never cite a decision number. Look up old numbers in `docs/decision-index.md`. `task docs:check`, run by `task lint`, enforces the ban on decision numbers in rule text, including Go source and GitHub configuration. It skips generated Go files (`*.gen.go` and `apps/api/internal/store/ent/**`, except the hand-written `ent/schema/`, which it checks).
- Cite the SAD by section and step, with the layer or named bullet where useful. Cite the spec by feature number and named bullet, and F13.2 examples by their opening words. Cite code by function name. Use these forms in code comments, tests and fixture and golden READMEs, without line-number citations. Preserve dated research snapshots as written.
- Keep the coverage manifest's `spec:<line>` keys and label each F13.2 row with its verbatim opening words. `checkF13Block` checks the labels and the block position. Keep the engine precedence comment aligned with the SAD precedence and reason catalog, and state no rule there that the SAD lacks.
- Reuse an existing Vietnamese UI or admin message and its English gloss when it covers a new case. Keep the spec copies in sync and copy any gloss quoted in a code comment from the current spec or SAD. Label nonblocking rule-set diagnostics “Warnings (authoring hints)”.
- Refer to the repository file that pins a dependency version. Give concrete versions for unpinned choices and recorded measurements.
