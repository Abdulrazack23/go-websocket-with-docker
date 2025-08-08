# 1. Base image
FROM golang:1.24.5

# 2. Set working directory
WORKDIR /app

# 3. Copy go files
COPY . .

# 4. Download dependencies
RUN go mod tidy

# 5. Build app
RUN go build -o server .

# 6. Run app
CMD ["./server"]
