# syntax=docker/dockerfile:1

FROM golang

# Install protoc (protobuf compiler)
RUN apt-get update && apt-get install -y protobuf-compiler

# Install Go plugins for protobuf and gRPC
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

ENV PATH="/go/bin:${PATH}"

# Set the working directory
WORKDIR /app

# Copy everything
COPY . .

# Generate gRPC code
RUN protoc --go_out=. --go-grpc_out=. proto/round.proto

# Build the Go binary
RUN go build -o node/node node/main.go

# Default command (can be overridden)
CMD ["./node/node", "node1"]
