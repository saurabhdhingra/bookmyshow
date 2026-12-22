# ---- Build stage ----
# Compile the Go API into a single static binary.
FROM golang:1.25-alpine AS build
WORKDIR /src

# Cache module downloads independently of source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO disabled -> fully static binary that runs on a minimal base image.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/bookmyshow ./cmd/api

# ---- Runtime stage ----
# Tiny image: just the binary plus CA certs.
FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser
COPY --from=build /bin/bookmyshow /usr/local/bin/bookmyshow
USER appuser
EXPOSE 8080
ENTRYPOINT ["bookmyshow"]
