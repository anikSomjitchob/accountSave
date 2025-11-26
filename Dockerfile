FROM golang:1.22-alpine

WORKDIR /app

# Copy only go.mod/go.sum first to leverage caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code
COPY . .

# Build the app (adjust path to main.go)
RUN go build -o app ./cmd/server/main.go

EXPOSE 8080

CMD ["./app"]
