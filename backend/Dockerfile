FROM golang:1.26.1-alpine AS builder

ENV CGO_ENABLED=0

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -trimpath -ldflags="-s -w" -o /app .

FROM alpine:3.23 AS final

COPY --from=builder --chown=65532:65532 /app /app

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["/app"]
