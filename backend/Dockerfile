FROM golang:1.27-alpine AS build
WORKDIR /src
ARG GOPROXY=https://proxy.golang.org|https://goproxy.io|https://goproxy.cn|direct
ENV GOPROXY=${GOPROXY}
COPY go.mod go.sum ./
RUN set -eu; \
    for attempt in 1 2 3; do \
      if go mod download; then break; fi; \
      if [ "$attempt" -eq 3 ]; then exit 1; fi; \
      echo "go mod download failed (attempt $attempt), retrying..."; \
      sleep 3; \
    done
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/server ./cmd/worker

# poppler-utils provides pdfinfo and pdftotext for PDF sources; ca-certificates for crawling https sites.
FROM alpine:3.23
ARG ALPINE_MIRROR=https://dl-cdn.alpinelinux.org/alpine
RUN sed -i "s|https://dl-cdn.alpinelinux.org/alpine|${ALPINE_MIRROR%/}|g" /etc/apk/repositories \
    && apk add --no-cache poppler-utils ca-certificates tzdata ffmpeg \
    && addgroup -S -g 10001 app && adduser -S -u 10001 -G app -h /home/app app \
    && mkdir -p /data/uploads && chown app:app /data/uploads
COPY --from=build /out/server /out/worker /app/
USER app
ENV UPLOAD_DIR=/data/uploads
EXPOSE 8080
# The worker image is the same: run it with `entrypoint: ["/app/worker"]`.
ENTRYPOINT ["/app/server"]
