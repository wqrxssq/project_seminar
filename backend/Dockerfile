# One image recipe for every service. Build context is the backend module root:
#   docker build --build-arg SERVICE=content -t kvartirnik/content .
FROM golang:1.27.5-alpine AS build
ARG SERVICE
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    test -n "$SERVICE" && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service "./cmd/$SERVICE"

FROM scratch
COPY --from=build /out/service /service
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --retries=12 CMD ["/service", "healthcheck"]
ENTRYPOINT ["/service"]
