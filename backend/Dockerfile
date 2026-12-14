FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/server ./cmd/worker

# poppler-utils provides pdfinfo and pdftotext for PDF sources; ca-certificates for crawling https sites.
FROM alpine:3.23
RUN apk add --no-cache poppler-utils ca-certificates tzdata ffmpeg \
    && addgroup -S -g 10001 app && adduser -S -u 10001 -G app -h /home/app app \
    && mkdir -p /data/uploads && chown app:app /data/uploads
COPY --from=build /out/server /out/worker /app/
USER app
ENV UPLOAD_DIR=/data/uploads
EXPOSE 8080
# The worker image is the same: run it with `entrypoint: ["/app/worker"]`.
ENTRYPOINT ["/app/server"]
