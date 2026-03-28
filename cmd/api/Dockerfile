FROM golang:1.25-alpine AS builder
WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY sql ./sql
COPY migrations ./migrations
COPY atlas.hcl ./atlas.hcl
RUN CGO_ENABLED=0 GOOS=linux go build -o /workspace/bin/api ./cmd/api

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /workspace/bin/api /usr/local/bin/api
COPY --from=builder /workspace/migrations /migrations
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
