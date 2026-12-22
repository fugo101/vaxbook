#!/bin/sh
set -eu

root=$(git rev-parse --show-toplevel)
cd "$root"

# Keep NUL delimiters so paths with spaces or newlines reach the checker intact.
paths=$(mktemp)
trap 'rm -f "$paths"' EXIT
trap 'exit 1' HUP INT TERM
git ls-files -z --cached > "$paths"

xargs -0 sh -c '
    pattern="(^|[^A-Za-z0-9_])E?Q[0-9]{1,3}[a-d]?([^A-Za-z0-9_]|$)"
    failed=0
    for file do
        case "$file" in
            apps/api/internal/store/ent/schema/*)
                ;;
            *.gen.go|apps/api/internal/store/ent/*|go.sum|*/go.sum|docs/research/*|docs/decision-index.md)
                continue
                ;;
        esac
        [ -f "$file" ] || continue

        case "$file" in
            docs/feature-spec-mvp.md|docs/feature-spec-mvp.vi.md)
                # Blank the historical appendices to preserve the file line numbers.
                contents=$(awk "
                    /^## (Appendix|Phụ lục) A([[:space:]]|$)/ { historical = 1 }
                    /^## (Appendix|Phụ lục) F([[:space:]]|$)/ { historical = 0 }
                    historical { print \"\"; next }
                    { print }
                " "$file") || exit 1
                matches=$(printf "%s\n" "$contents" | LC_ALL=C grep -InE "$pattern")
                result=$?
                ;;
            *)
                matches=$(LC_ALL=C grep -InE "$pattern" "./$file")
                result=$?
                ;;
        esac
        case "$result" in
            0)
                printf "%s\n" "$matches" |
                    while IFS=: read -r line rest; do
                        printf "%s:%s: Cite the doc section by name and number or the issue/PR (#N) instead (CODING_STANDARDS.md).\n" "$file" "$line"
                    done >&2
                failed=1
                ;;
            1) ;;
            *) failed=1 ;;
        esac
    done
    exit "$failed"
' check-decision-numbers < "$paths"
