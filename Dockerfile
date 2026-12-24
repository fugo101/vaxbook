# Single static binary on distroless, non-root (SAD §10).

FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS go
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY go.mod go.sum ./

# The engine for the browser, which the web build takes in. A stage of its own,
# so a change to the server or the web app does not build it again.
FROM go AS wasm
COPY engine/ engine/
COPY ruleset/ ruleset/
COPY scripts/build-wasm.sh scripts/
RUN --mount=type=cache,target=/root/.cache/go-build \
    sh scripts/build-wasm.sh /out

# The web app, which the Go build embeds.
FROM node:26-trixie-slim@sha256:a74d637856659a6f5bb7e8e815a0c9c0be1901711ae0d0279c1e8a53e8d0c27e AS web
WORKDIR /src/apps/web
COPY apps/web/package.json apps/web/pnpm-lock.yaml apps/web/pnpm-workspace.yaml ./
COPY apps/web/typegen/package.json typegen/
# package.json names the pnpm version. Node no longer ships corepack.
RUN npm install --global --allow-scripts=pnpm "$(node -p 'require("./package.json").packageManager')"
# Not the type generators: their output is committed.
RUN --mount=type=cache,target=/pnpm-store \
    pnpm install --frozen-lockfile --filter @vaxbook/web --store-dir /pnpm-store
COPY apps/web/ ./
COPY --from=wasm /out src/engine/build
RUN pnpm build

FROM go AS build
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY apps/ apps/
COPY contracts/ contracts/
COPY engine/ engine/
COPY ruleset/ ruleset/
COPY --from=web /src/apps/web/dist apps/web/dist
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/vaxbook ./apps/api/cmd/vaxbook

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/vaxbook /vaxbook
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s CMD ["/vaxbook", "healthcheck"]
ENTRYPOINT ["/vaxbook"]
