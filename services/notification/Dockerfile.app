# ---------- BUILD STAGE ----------
FROM golang:1.26.0-alpine3.22 AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set work directory
WORKDIR /app/notification

# Copy and download app dependencies
COPY services/shared/go.mod services/shared/go.sum ../shared/
COPY services/notification/go.mod services/notification/go.sum ./
RUN go mod download

# Copy app source
COPY services/shared/configs ../shared/configs
COPY services/shared/constants ../shared/constants
COPY services/shared/contract/events/v1 ../shared/contract/events/v1
COPY services/shared/infra/database ../shared/infra/database
COPY services/shared/infra/logger ../shared/infra/logger
COPY services/shared/infra/mailer ../shared/infra/mailer
COPY services/shared/infra/subscriber ../shared/infra/subscriber
COPY services/shared/infra/tracer ../shared/infra/tracer
COPY services/shared/libs/ce ../shared/libs/ce
COPY services/shared/libs/middlewares/event ../shared/libs/middlewares/event
COPY services/shared/libs/utils ../shared/libs/utils
COPY services/shared/runtime/worker ../shared/runtime/worker
COPY services/notification/cmd/app ./cmd/app
COPY services/notification/configs ./configs
COPY services/notification/internal ./internal

# Build app binary
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/app cmd/app/main.go

# ---------- RUNTIME STAGE ----------
FROM alpine:3.22

# Install runtime dependencies
RUN apk add --no-cache ca-certificates

# Set work directory
WORKDIR /root

# Copy from the build stage
COPY --from=builder /app/notification/bin ./bin
COPY --from=builder /app/notification/configs ./configs

# Set entrypoint
ENTRYPOINT ["./bin/app"]
