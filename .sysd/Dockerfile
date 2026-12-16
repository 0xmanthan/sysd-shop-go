# Your shop's container (Go). You don't edit this: src/ is mounted in and compiled when the app starts
# (run.sh), so your edits need no rebuild. Build context: the repo root (see compose.yml).
FROM golang:1.27-alpine AS toolchain
# No debug info (DWARF) in compiled code: about a third smaller, and Go's stack traces don't need it.
ENV CGO_ENABLED=0 GOFLAGS="-mod=readonly -gcflags=all=-dwarf=false" GOTOOLCHAIN=local
# Trim the Go install to what `go build` needs: no tests, docs, the toolchain's own sources (src/cmd),
# or tools only `go test`/`go fix` use. The compiler, linker and standard library stay.
RUN cd /usr/local/go && rm -rf test api doc misc src/cmd bin/gofmt \
      pkg/tool/*/cover pkg/tool/*/fix pkg/tool/*/vet pkg/tool/*/preprofile pkg/tool/*/cgo && \
    find src -name '*_test.go' -delete && find src -depth -type d -name testdata -exec rm -rf {} +
WORKDIR /app
COPY go.mod go.sum ./
# Download the libraries and compile them once, so starting the shop only compiles your code (a few seconds).
RUN go mod download && go build github.com/jackc/pgx/v5/pgxpool github.com/redis/go-redis/v9 github.com/rabbitmq/amqp091-go \
      github.com/prometheus/client_golang/prometheus/promhttp golang.org/x/sync/singleflight && \
    find /go/pkg/mod -name '*_test.go' -delete && find /go/pkg/mod -depth -type d -name testdata -exec rm -rf {} + && \
    find /go/pkg/mod/cache/download -name '*.zip' -delete

# The image itself: Alpine plus the trimmed Go, the libraries and their compiled code.
FROM alpine:3.23
ENV GOROOT=/usr/local/go GOPATH=/go PATH=/usr/local/go/bin:/go/bin:$PATH \
    CGO_ENABLED=0 GOFLAGS="-mod=readonly -gcflags=all=-dwarf=false" GOTOOLCHAIN=local
COPY --from=toolchain /usr/local/go /usr/local/go
COPY --from=toolchain /go/pkg/mod /go/pkg/mod
COPY --from=toolchain /root/.cache/go-build /root/.cache/go-build
WORKDIR /app
COPY go.mod go.sum ./
COPY .sysd/run.sh ./
EXPOSE 8080
# run.sh compiles src/ into /cache (skipped if src/ hasn't changed), then runs it.
# ROLE=worker runs the background worker (05) instead of the web server.
CMD ["sh", "run.sh"]
