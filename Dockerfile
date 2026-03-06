FROM golang:1.24.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/blundersen ./cmd/blundersen

FROM alpine:3.20

RUN apk add --no-cache ca-certificates && update-ca-certificates

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /out/blundersen /usr/local/bin/blundersen

USER app

ENTRYPOINT ["/usr/local/bin/blundersen"]
