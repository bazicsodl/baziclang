FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY cmd/axiom-registry ./cmd/axiom-registry
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/axiom-registry ./cmd/axiom-registry

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/axiom-registry /usr/local/bin/axiom-registry
COPY packages /app/packages
ENV AXIOM_REGISTRY_DATA_DIR=/app/data
ENV AXIOM_REGISTRY_SEED_DIR=/app/packages
ENV PORT=8787
EXPOSE 8787
CMD ["axiom-registry"]
