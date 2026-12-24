# VaxBook

A neutral vaccination record for users in Vietnam. Product spec: [`docs/feature-spec-mvp.md`](docs/feature-spec-mvp.md). Architecture: [`docs/sad.md`](docs/sad.md) and [`docs/adr/`](docs/adr/). Terms: [`GLOSSARY.md`](GLOSSARY.md).

## Backend development

You need Go 1.27 or later (`GOTOOLCHAIN=auto` fetches one that `go.mod` accepts; CI and the image use the version in the `Dockerfile`), Docker, Node 26 (`task test` also runs the engine tests as WASM under Node) and pnpm (`npm install -g pnpm`; it switches to the version that `apps/web/package.json` names). Go tools are pinned in `tools/go.mod`. If you have not installed [Task](https://taskfile.dev), run `go tool -modfile=tools/go.mod task <name>` instead of `task <name>`.

```sh
task test                     # Go tests against a throwaway Postgres (testcontainers), the WASM engine run, web unit tests
task lint                     # golangci-lint, engine/ and ruleset/ as js/wasm, then the web checks
task gen                      # regenerate code from contracts/ and the ent schema
task build                    # the web app, then dist/vaxbook with it embedded
task migrate:diff NAME=foo    # write a goose migration for ent schema changes
task gen:check                # what CI runs: generated code and migrations are up to date
task bench                    # engine benchmark, native and js/wasm, then its size and start in Chromium; needs what task e2e needs (not run in CI)
task docker:smoke             # build the image and run CI's image smoke test on it against a throwaway Postgres

cp .env.example .env.dev      # then edit; never commit real values
task run                      # starts compose.dev.yaml Postgres and the server on :8080
```

## Web development

The web app is in `apps/web` (React, Vite, TypeScript). The binary embeds its build, so `task run` serves the app as of the last `task web:build`, and without one it serves the API only.

`src/engine` runs the recommendation engine in the browser. `task build:wasm` builds it from `engine/` with Go into `src/engine/build`, which is not committed; `web:dev`, `web:build` and `e2e` run it for you. The web build makes the engine's brotli copy, which takes about 10 seconds, and fails when that copy is over the size budget (SAD §5.5).

```sh
task web:dev                  # Vite dev server with /api and /rules proxied to `task run` on :8080
task web:gen                  # TypeScript types from contracts/, committed in src/contracts
task web:lint                 # type check, oxlint and oxfmt --check (pnpm format rewrites)
task web:test                 # Vitest
task e2e:browsers             # once: the Playwright browsers
task build:wasm               # the engine for the browser, after a change to engine/ or ruleset/ while web:dev runs
task e2e                      # build the binary and run Playwright against it and a throwaway Postgres
```

The type generators are a package of their own, `apps/web/typegen`, on TypeScript 5: openapi-typescript needs that compiler API.

### Dependency updates

Dependabot (`.github/dependabot.yml`) opens PRs every Monday for `go.mod`, `tools/go.mod`, `apps/web`, GitHub Actions and the Docker images; each PR waits for owner review. A version it bumps is named in one place that everything else reads, so its PR needs no other edit. The exceptions, and the versions it leaves to a person:

- Go: the `golang` image in the `Dockerfile` names the version that ships, and CI installs that same version (`scripts/go-version.sh`). The `go` lines of `go.mod` and `tools/go.mod` are only minimums, so they may stay behind. Raise them by hand when the code needs a newer Go, and after a new minor version (1.28), because they also choose Go's compatibility defaults (`GODEBUG`). A new minor also needs a golangci-lint built with it: bump that first, or lint fails on the image PR.
- `ent` and `oapi-codegen` come in PRs of their own, which fail the generated code check when the new version generates other code: run `task gen` in that PR, review the new code and commit it.
- `apps/web/typegen`: bump its generators by hand, then run `task web:gen`. They stay on TypeScript 5.
- Postgres: bump the major in `compose.dev.yaml` and `store.PostgresImage` together (`TestPostgresImageMatchesCompose`), in step with production. The dev volume must then be new (`task db:down -- -v`).
- golangci-lint: edit `.golangci-lint-version`; the Taskfile and CI both read it.
- Node: `TestNodeVersionAgrees` keeps `ci.yml`, the Taskfile, the Dockerfile and `apps/web/package.json` (`engines`, `@types/node`) on one major. The Freshness workflow opens an issue when golangci-lint or the Node LTS major falls behind.
- pnpm: the `packageManager` field of `apps/web/package.json` is its one source, which CI and the Dockerfile read. Bump it by hand.
- Tidy the tools module from its own directory (`cd tools && go mod tidy`), as Dependabot does. `task gen:check` fails if `go.mod` or `tools/go.mod` is not tidy.

In dev, `VAXBOOK_MAILER=console` writes sign-in codes to the server log instead of sending email.

The API contract is [`contracts/openapi.yaml`](contracts/openapi.yaml). Write requests need the header `X-VaxBook-CSRF: 1`.

## Contributing

Issues and pull requests are welcome; see [`CONTRIBUTING.md`](CONTRIBUTING.md). Everyone follows the [Code of Conduct](CODE_OF_CONDUCT.md). Report vulnerabilities privately as described in [`SECURITY.md`](SECURITY.md). For questions, see [`SUPPORT.md`](SUPPORT.md). The web app targets WCAG 2.2 level AA; see [`ACCESSIBILITY.md`](ACCESSIBILITY.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE) and [`NOTICE`](NOTICE).
