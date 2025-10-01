FROM golang:1.25.1-alpine

WORKDIR /app

# Install git & air (live reload tool)
RUN apk add --no-cache git \
    && go install github.com/air-verse/air@latest

# Copy dependency dulu (biar cache aman)
COPY go.mod go.sum ./
RUN go mod download

# Copy semua kode
COPY . .

# Jalankan dengan air
CMD ["air", "-c", ".air.toml"]
