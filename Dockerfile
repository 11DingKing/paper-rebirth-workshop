FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -o /out/paper-rebirth ./cmd/server
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /out/paper-rebirth /app/paper-rebirth
ENV APP_ADDR=:8080 APP_DATABASE=/app/data/paper-rebirth.db
RUN apt-get update && apt-get install -y --no-install-recommends wget ca-certificates && rm -rf /var/lib/apt/lists/* && mkdir -p /app/data
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --retries=10 CMD wget -qO- http://127.0.0.1:8080/readyz || exit 1
ENTRYPOINT ["/app/paper-rebirth"]
