# Technologies (Microservice)
 - Go, gRPC, RabbitMq, Elastic Search
# Initialize a service with Go
 - go mod init {service folder name} stockService

# Generate auto code for proto file
 - if protoc not install at first install protoc 

# Run these two command for generate auto code for proto file
# Install Go plugins
 - go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
 - go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Verify Go plugins installed
 - protoc-gen-go --version
 - protoc-gen-go-grpc --version

# Run the protoc
 - protoc --go_out=. --go-grpc_out=. order.proto {order.proto is file name of proto file}