# Basic Go gRPC client and server

This is the basic gRPC client and server written in GO.

We have implemented a simple gRPC server and client with the following functionality:

- simple RPC
- server-side streaming RPC
- client-side streaming RPC
- bidirectional streaming RPC

### To generate .pb.go file

```bash
  protoc --go_out=. --go-grpc_out=. proto/greet.proto
```
