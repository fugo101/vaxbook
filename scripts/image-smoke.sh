#!/usr/bin/env bash
# image-smoke.sh IMAGE: run the built image the way a deploy does and check
# what the deploy relies on (issue #101, SAD §10): the image runs as a non-root
# user, VAXBOOK_ENV=prod refuses the console mailer, and against a throwaway
# Postgres the binary applies every migration, answers /healthz with 200,
# serves the current rule set (issue #104: /api/v1/ruleset/current answers 200
# with X-RuleSet-Version, and the SHA-256 of the file at its url is its
# checksum), serves the web app (issue #134: / is HTML with the CSP, the hashed
# asset it names is immutable, and an unknown API path is still a 404 problem)
# and the engine (issue #140: with brotli to a client that accepts it, else as a
# plain .wasm file),
# `vaxbook healthcheck` exits 0, and SIGTERM exits 0.
#
# CI runs it in the "Container image builds" job. Locally: task docker:smoke
# (builds the image first). Needs Docker, curl and openssl.
set -euo pipefail

image=${1:?usage: image-smoke.sh IMAGE}
root=$(cd "$(dirname "$0")/.." && pwd)
# The Postgres image of compose.dev.yaml, which store.PostgresImage follows
# (TestPostgresImageMatchesCompose).
pg_image=$(sed -nE 's/^[[:space:]]+image:[[:space:]]*"?(postgres:[^"[:space:]]+).*/\1/p' "$root/compose.dev.yaml" | head -n 1)
migrations=$(find "$root/apps/api/internal/store/migrations" -name '*.sql' | wc -l | tr -d ' ')
name=vaxbook-smoke-$$
pepper=$(openssl rand -base64 48)

tmp=$(mktemp -d)

cleanup() {
	rm -rf "$tmp"
	# -v: the Postgres image declares a volume, which would otherwise stay behind.
	docker rm -f -v "$name-app" "$name-db" >/dev/null 2>&1 || true
	docker network rm "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

fail() {
	echo "image-smoke: FAIL: $*" >&2
	if docker container inspect "$name-app" >/dev/null 2>&1; then
		echo "--- server log" >&2
		docker logs "$name-app" >&2 || true
	fi
	exit 1
}

# 1. The image runs as a non-root user.
user=$(docker image inspect -f '{{.Config.User}}' "$image")
case ${user%%:*} in
"" | root | 0) fail "image user is '$user', want a non-root user" ;;
esac
echo "ok: image user is $user"

# 2. prod refuses the console mailer, before it touches the database (the URL
# points nowhere, so a server that did not refuse would fail differently).
set +e
out=$(docker run --rm -e VAXBOOK_ENV=prod -e VAXBOOK_MAILER=console \
	-e VAXBOOK_DATABASE_URL=postgres://vaxbook@127.0.0.1:1/vaxbook -e VAXBOOK_APP_HOST=localhost \
	-e VAXBOOK_OTP_PEPPER="$pepper" "$image" 2>&1)
rc=$?
set -e
[ "$rc" -ne 0 ] || fail "VAXBOOK_ENV=prod with VAXBOOK_MAILER=console exited 0"
grep -q 'VAXBOOK_MAILER=console' <<<"$out" || fail "VAXBOOK_ENV=prod with VAXBOOK_MAILER=console: exit $rc, but not refused for the mailer: $out"
echo "ok: VAXBOOK_ENV=prod refuses the console mailer (exit $rc)"

# 3. Start Postgres and the server on a private network.
docker network create "$name" >/dev/null
docker run -d --name "$name-db" --network "$name" \
	-e POSTGRES_USER=vaxbook -e POSTGRES_PASSWORD=vaxbook -e POSTGRES_DB=vaxbook "$pg_image" >/dev/null
for i in $(seq 60); do
	# TCP, not the socket: the image's first-start init server listens on the socket only.
	docker exec "$name-db" pg_isready -q -h 127.0.0.1 -U vaxbook -d vaxbook && break
	[ "$i" -lt 60 ] || fail "$pg_image not ready after 60s"
	sleep 1
done
docker run -d --name "$name-app" --network "$name" -p 127.0.0.1::8080 \
	-e VAXBOOK_ENV=dev -e VAXBOOK_MAILER=console -e VAXBOOK_APP_HOST=localhost \
	-e VAXBOOK_OTP_PEPPER="$pepper" \
	-e VAXBOOK_DATABASE_URL="postgres://vaxbook:vaxbook@$name-db:5432/vaxbook?sslmode=disable" \
	"$image" >/dev/null
addr=$(docker port "$name-app" 8080/tcp | head -n 1)

# 4. /healthz answers 200.
for i in $(seq 60); do
	code=$(curl -s -m 5 -o /dev/null -w '%{http_code}' "http://$addr/healthz" || true)
	[ "$code" = 200 ] && break
	[ "$(docker inspect -f '{{.State.Running}}' "$name-app")" = true ] || fail "server exited during startup"
	[ "$i" -lt 60 ] || fail "/healthz answered '$code' after 60s, want 200"
	sleep 1
done
echo "ok: /healthz answers 200"

# 5. The app host serves the current rule set. Requests name the app host,
# localhost: 127.0.0.1 matches no app route. Values are read with sed, so the
# script needs no JSON tool.
current=$(curl -s -m 5 -D - -H 'Host: localhost' "http://$addr/api/v1/ruleset/current" | tr -d '\r') ||
	fail "GET /api/v1/ruleset/current failed"
status=$(sed -nE '1s/^HTTP\/[0-9.]+ ([0-9]+).*/\1/p' <<<"$current")
[ "$status" = 200 ] || fail "GET /api/v1/ruleset/current answered '$status', want 200: $current"
version=$(grep -i '^x-ruleset-version:' <<<"$current" | cut -d' ' -f2 || true)
[ -n "$version" ] || fail "GET /api/v1/ruleset/current has no X-RuleSet-Version: $current"
body=$(tail -n 1 <<<"$current")
checksum=$(sed -nE 's/.*"checksum":"([0-9a-f]{64})".*/\1/p' <<<"$body")
url=$(sed -nE 's/.*"url":"(\/rules\/[^"]+)".*/\1/p' <<<"$body")
[ -n "$checksum" ] || fail "GET /api/v1/ruleset/current: no checksum in $body"
[ "$url" = "/rules/$version.json" ] || fail "GET /api/v1/ruleset/current: url '$url', want /rules/$version.json"
sum=$(curl -sf -m 5 -H 'Host: localhost' "http://$addr$url" | openssl dgst -sha256 | sed 's/^.*= //') ||
	fail "GET $url failed"
[ "$sum" = "$checksum" ] || fail "SHA-256 of $url is $sum, want the checksum $checksum"
echo "ok: rule set $version is served, and the SHA-256 of $url is its checksum"

# 6. The app host serves the web app, and the API's misses stay problems.
csp="default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
# get PATH prints the response headers and body of GET PATH on the app host.
get() { curl -s -m 5 -D - -H 'Host: localhost' "http://$addr$1" | tr -d '\r'; }
# require WHAT RESPONSE STATUS HEADER_REGEX... checks the status and headers.
require() {
	local what=$1 response=$2 status=$3 headers pattern
	shift 3
	headers=$(sed '/^$/q' <<<"$response")
	grep -qE "^HTTP/[0-9.]+ $status" <<<"$headers" || fail "$what: want $status: $headers"
	for pattern; do
		grep -qiE "^$pattern" <<<"$headers" || fail "$what: no header '$pattern': $headers"
	done
}
page=$(get /) || fail "GET / failed"
require "GET /" "$page" 200 'content-type: text/html'
grep -qixF "content-security-policy: $csp" <<<"$page" || fail "GET /: not the web CSP: $page"
asset=$(grep -oE '"/assets/[^"]+\.js"' <<<"$page" | head -n 1 | tr -d '"' || true)
[ -n "$asset" ] || fail "GET /: the page names no script under /assets/: $page"
# The body is not kept: a shell variable cannot hold every byte of an asset.
headers=$(curl -s -m 5 -o /dev/null -D - -H 'Host: localhost' "http://$addr$asset" | tr -d '\r') ||
	fail "GET $asset failed"
require "GET $asset" "$headers" 200 'content-type: text/javascript' 'cache-control: .*immutable'
miss=$(get /api/v1/nope) || fail "GET /api/v1/nope failed"
require "GET /api/v1/nope" "$miss" 404 'content-type: application/problem\+json'
echo "ok: the web app is served, $asset is immutable, and /api/v1/nope is a 404 problem"

# 7. The app host serves the engine. No page names its file yet, so the name
# comes from the file list embedded in the binary.
docker cp "$name-app:/vaxbook" "$tmp/vaxbook" >/dev/null || fail "cannot copy /vaxbook out of the container"
engine=$(LC_ALL=C grep -aoE 'assets/engine-[A-Za-z0-9_-]{8}\.wasm' "$tmp/vaxbook" | sort -u || true)
[ "$(wc -w <<<"$engine")" -eq 1 ] || fail "want one engine.wasm in the binary, got '$engine'"
# get_engine ACCEPT_ENCODING FILE saves the body as sent and prints the headers.
get_engine() {
	curl -s -m 30 -o "$2" -D - -H 'Host: localhost' -H "Accept-Encoding: $1" "http://$addr/$engine" | tr -d '\r'
}
headers=$(get_engine br "$tmp/engine.br") || fail "GET /$engine with brotli failed"
require "GET /$engine with brotli" "$headers" 200 'content-type: application/wasm' 'content-encoding: br$' \
	'vary: accept-encoding$' 'cache-control: .*immutable'
headers=$(get_engine identity "$tmp/engine.wasm") || fail "GET /$engine failed"
require "GET /$engine" "$headers" 200 'content-type: application/wasm' 'vary: accept-encoding$'
! grep -qi '^content-encoding:' <<<"$headers" || fail "GET /$engine: encoded for a client that accepts no encoding: $headers"
[ "$(head -c 4 "$tmp/engine.wasm" | od -An -tx1 | tr -d ' \n')" = 0061736d ] || fail "GET /$engine: not a WebAssembly file"
sizes="$(wc -c <"$tmp/engine.br" | tr -d ' ') bytes with brotli, $(wc -c <"$tmp/engine.wasm" | tr -d ' ') without"
echo "ok: /$engine is served: $sizes"

# 8. Every migration ran.
applied=$(docker exec "$name-db" psql -U vaxbook -d vaxbook -tAc \
	'SELECT count(*) FROM goose_db_version WHERE version_id > 0 AND is_applied' 2>&1) ||
	fail "no goose_db_version table: $applied"
[ "$applied" = "$migrations" ] || fail "$applied migrations applied, want $migrations"
echo "ok: $applied migrations applied"

# 9. The image's health check command exits 0.
docker exec "$name-app" /vaxbook healthcheck || fail "vaxbook healthcheck exited $?"
echo "ok: vaxbook healthcheck exits 0"

# 10. SIGTERM exits 0.
docker kill -s TERM "$name-app" >/dev/null
for i in $(seq 30); do
	[ "$(docker inspect -f '{{.State.Running}}' "$name-app")" = false ] && break
	[ "$i" -lt 30 ] || fail "server still running 30s after SIGTERM"
	sleep 1
done
rc=$(docker inspect -f '{{.State.ExitCode}}' "$name-app")
[ "$rc" = 0 ] || fail "server exited $rc after SIGTERM, want 0"
echo "ok: SIGTERM exits 0"
