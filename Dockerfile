FROM golang:1.25 AS builder

WORKDIR /src

# copy dependencies
COPY go.mod go.sum ./
RUN go mod download

# copy source code
COPY . .

# build binary static (tidak butuh glibc)
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/server ./cmd/server

# Stage 2: final image (lebih ringan)
FROM alpine:3.20

WORKDIR /app

# install CA certificates untuk HTTPS dan buat user non-root
RUN apk add --no-cache ca-certificates \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

# copy hasil build dari stage builder dengan kepemilikan non-root
COPY --from=builder --chown=appuser:appgroup /bin/server /app/server

USER appuser

EXPOSE 8080
CMD ["/app/server"]
