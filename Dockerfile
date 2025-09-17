FROM --platform=$BUILDPLATFORM golang:latest AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY "cmd/migrate/main.go" .
COPY "cmd/migrate/migrations" /app/migrations

ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o ./migrate ./main.go

FROM scratch
COPY --from=builder /app/migrate /migrate
COPY --from=builder /app/migrations /migrations
CMD ["/migrate"]
#docker build --platform linux/amd64/v2 -t jordenndev/saxsspot-tracker-migrator .