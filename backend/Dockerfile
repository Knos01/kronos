# The Kronos backend as a container image: one static binary. How to run it:
# docs/operations/local-stack.md.

# The same Go version as go.mod. If go.mod asks for a newer one, the build
# stops with an error.
FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /kronos ./cmd/kronos

# Nothing else is needed: the time zone rules and the migrations are inside
# the binary. The certificates let it check that it talks to Telegram.
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /kronos /kronos
# Any number except 0: the backend needs no root rights and writes no files.
USER 10001:10001
ENTRYPOINT ["/kronos"]
