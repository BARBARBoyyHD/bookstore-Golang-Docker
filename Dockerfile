FROM golang:1.25-alpine

WORKDIR /app

# Install Air
RUN go install github.com/air-verse/air@latest

# Copy go mod files first
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire project (very important)
COPY . .

COPY .env .env
# Expose your API port (example 8080)
EXPOSE 8080

# Start Air with config
CMD ["air", "-c", ".air.toml"]
