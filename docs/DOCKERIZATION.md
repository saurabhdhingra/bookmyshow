# 🐳 Dockerization — a hands-on walkthrough

This project is a good vehicle for *actually understanding* Docker, because it has the
three pieces most real apps have: a **frontend**, a **backend**, and a **database**. This
doc explains every Docker decision in plain language.

> If you're new: a **container** is a lightweight, isolated process that bundles your app
> with everything it needs to run (libraries, runtime, config). An **image** is the
> read-only template a container is started from. A **Dockerfile** is the recipe for
> building an image. **Docker Compose** runs several containers together.

---

## 1. The big picture

```
docker compose up --build
        │
        ├── builds image from ./Dockerfile            → backend  (Go binary)
        ├── builds image from ./frontend/Dockerfile   → frontend (nginx + static files)
        └── pulls postgres:16-alpine                   → db
                │
                └── starts all three on a private network, in dependency order
```

You run **one command** and get a working app at http://localhost:3000. That's the whole
pitch of Compose: your app's infrastructure is described in code (`docker-compose.yml`) and
is reproducible on any machine with Docker.

---

## 2. Multi-stage builds (and why the images are tiny)

Both Dockerfiles use **multi-stage builds**. The idea: use a big image *to build*, then
copy only the finished artifact into a tiny image *to run*.

### Backend — `Dockerfile`

```dockerfile
# ---- Build stage ----
FROM golang:1.25-alpine AS build          # ~300 MB: full Go toolchain
WORKDIR /src
COPY go.mod go.sum ./                       # copy manifests first...
RUN go mod download                         # ...so this layer is cached unless deps change
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/bookmyshow ./cmd/api

# ---- Runtime stage ----
FROM alpine:3.20                            # ~7 MB base
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser
COPY --from=build /bin/bookmyshow /usr/local/bin/bookmyshow   # copy ONLY the binary
USER appuser                                # don't run as root
EXPOSE 8080
ENTRYPOINT ["bookmyshow"]
```

Key ideas:
- **`CGO_ENABLED=0`** builds a fully *static* binary — no OS libraries needed at runtime,
  so it runs on a near-empty base image.
- **`-ldflags="-s -w"`** strips debug info to shrink the binary.
- The final image carries **just the binary + CA certs**, not the Go compiler. Result:
  tens of MB instead of hundreds.
- **Copy `go.mod`/`go.sum` before the source.** Docker caches each layer; dependencies only
  re-download when the manifests change, not on every code edit.
- **Run as a non-root user** (`appuser`) — a basic security best practice.

### Frontend — `frontend/Dockerfile`

```dockerfile
# ---- Build stage ----
FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci                                  # reproducible install from package-lock.json
COPY . .
ENV VITE_API_URL=/api                       # same-origin API in the container
RUN npm run build                           # Vite outputs static files to /app/dist

# ---- Runtime stage ----
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html   # copy ONLY the built bundle
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

The runtime image has **no Node.js at all** — just nginx serving pre-built HTML/JS/CSS.
That's correct: a React app compiles down to static files; you don't need Node to *serve*
them.

---

## 3. nginx: serving the SPA and proxying the API

`frontend/nginx.conf` does two jobs:

```nginx
location / {
    try_files $uri $uri/ /index.html;   # SPA fallback: deep links & refresh work
}
location /api/ {
    proxy_pass http://backend:8080/api/; # reverse-proxy to the Go container
}
```

- **SPA fallback:** React Router handles routing in the browser. If a user refreshes on
  `/bookings`, nginx must still return `index.html` (there's no `/bookings` file on disk).
- **Reverse proxy:** `/api/*` is forwarded to the backend container. Because the browser
  only ever talks to `localhost:3000`, everything is **same-origin** and we don't need CORS
  in the Docker setup. (CORS middleware still exists in the Go API for local Vite dev, where
  the frontend is on `:5173` and the API on `:8080`.)

Note `http://backend:8080` — **`backend` is a hostname**, not something you configured in
`/etc/hosts`. That's Compose's doing (next section).

---

## 4. Compose: networking, dependency order, volumes

`docker-compose.yml` defines three **services**: `db`, `backend`, `frontend`.

### Service discovery by name
Compose puts all services on a shared private network and runs a DNS server, so
`backend` can reach the database at `db:5432`, and nginx can reach the API at
`backend:8080`. **You never hardcode IP addresses.**

### Ordered, healthy startup
```yaml
db:
  healthcheck:
    test: ["CMD-SHELL", "pg_isready -U postgres -d bookmyshow"]
backend:
  depends_on:
    db:
      condition: service_healthy     # wait until Postgres actually accepts connections
```
`depends_on` alone only waits for a container to *start*; a `healthcheck` + `condition:
service_healthy` waits until Postgres is genuinely *ready*, avoiding "connection refused"
on boot.

### Persistent data
```yaml
volumes:
  pgdata:
```
Containers are ephemeral — delete one and its filesystem is gone. A **named volume**
(`pgdata`) stores Postgres data *outside* the container, so your bookings survive
`docker compose restart`. Running `docker compose down -v` deletes the volume too, which is
how you reset to a fresh seeded database.

### Ports
```yaml
frontend: ports: ["3000:80"]   # host:container — your machine's 3000 → nginx's 80
backend:  ports: ["8080:8080"] # exposed for direct API testing
```
Only `frontend` and `backend` publish ports to your machine. `db` is reachable *inside* the
network but not published — the database isn't exposed to the host, which is good hygiene.

### Config via environment
The backend reads DB credentials and the JWT secret from environment variables set in
Compose. The Go code was written so a missing `.env` file is fine — in containers the
environment supplies everything. **Never bake secrets into an image**; pass them at runtime.

---

## 5. Everyday commands

```bash
docker compose up --build        # build + start everything (foreground)
docker compose up -d --build     # ...detached (background)
docker compose ps                # list running services
docker compose logs -f backend   # tail the backend's logs
docker compose exec db psql -U postgres -d bookmyshow   # open a DB shell
docker compose down              # stop & remove containers (keeps the volume)
docker compose down -v           # ...and delete the volume (fresh DB next time)
```

---

## 6. Mental model to keep

1. **Image = template, container = running instance.** You build images, you run containers.
2. **Each layer is cached.** Order Dockerfile steps cheap-to-expensive and copy dependency
   manifests before source to maximize cache hits.
3. **Build fat, ship thin.** Multi-stage builds keep the toolchain out of the final image.
4. **Compose is your app's wiring diagram.** Services, a private network, startup order,
   volumes, and config — all in one declarative file.
5. **Containers are disposable; state lives in volumes.** Treat the filesystem as
   throwaway and persist anything important explicitly.
