# Stage 1: bangun UI admin (SvelteKit static).
FROM node:22-alpine AS admin
WORKDIR /src/apps/admin
COPY apps/admin/package.json apps/admin/package-lock.json ./
RUN npm ci
COPY apps/admin ./
RUN npm run build

# Stage 2: bangun server MedHabit (Go, migrasi goose dan UI admin di-embed).
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY services/server ./services/server
COPY --from=admin /src/apps/admin/build/. ./services/server/internal/httpapi/adminui/dist/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' \
    -o /out/medhabit-api ./services/server/cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' \
    -o /out/admin-bootstrap ./services/server/cmd/admin-bootstrap \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' \
    -o /out/seed-catalog ./services/server/cmd/seed-catalog

FROM alpine:3.22
RUN addgroup -S medhabit && adduser -S -G medhabit medhabit \
 && apk add --no-cache ca-certificates tzdata wget
WORKDIR /app
COPY --from=build /out/medhabit-api /out/admin-bootstrap /out/seed-catalog /app/
COPY deploy/catalog-seed.json /app/catalog-seed.json
USER medhabit
EXPOSE 8090
ENTRYPOINT ["/app/medhabit-api"]
