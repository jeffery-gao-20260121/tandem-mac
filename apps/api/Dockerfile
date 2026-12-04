# syntax=docker/dockerfile:1
FROM node:26-bookworm-slim AS web
WORKDIR /src
ARG npm_config_registry
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml tsconfig.base.json ./
RUN npm install --global "$(node -p 'require("./package.json").packageManager')"
COPY packages packages
COPY apps/web apps/web
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile --filter @tandem/web...
RUN pnpm --filter @tandem/web build

FROM golang:1.27-alpine AS api
WORKDIR /src
ARG GOPROXY
COPY apps/api/go.mod apps/api/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY apps/api .
ARG VERSION
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w ${VERSION:+-X main.version=$VERSION}" -o /out/api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /out/api /api
COPY --from=web /src/apps/web/dist /web
EXPOSE 39300
HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --retries=3 CMD ["/api", "health"]
ENTRYPOINT ["/api"]
CMD ["serve"]
