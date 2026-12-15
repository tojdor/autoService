FROM golang:1.24.10-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal ./internal
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -o /api ./cmd/api

FROM migrate/migrate:v4.18.3 AS migrations
COPY migrations /migrations

FROM alpine:3.22 AS api
COPY --from=build /api /usr/local/bin/api
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/api"]
