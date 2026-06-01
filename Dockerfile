FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags="-s -w" -o pipulse ./cmd/daemon

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/pipulse .

EXPOSE 7777

CMD ["./pipulse"]