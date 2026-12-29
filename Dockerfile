# ZeroBounce Go SDK – test image (Go 1.27)
# The base is pinned by digest (the multi-arch index of golang:1.27-alpine); Dependabot moves it.
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa

WORKDIR /app

COPY . .

RUN go mod download

# The tests run as a non-root user whose HOME is /, so Go's default build cache
# (~/.cache/go-build) is not writable. Keep the build cache in /tmp; the module cache
# (/go/pkg/mod, filled above) is only read at test time.
ENV GOCACHE=/tmp/go-build

# -short skips integration tests that call the real API

USER 65532:65532

CMD ["go", "test", "./...", "-cover", "-short", "-v"]
