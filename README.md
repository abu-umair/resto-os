### Generate proto service
```bash
protoc --go_out=./pb --go-grpc_out=./pb --proto_path=./proto --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative service/service.proto
```
### Run main.go
```bash
go run cmd/grpc/main.go
```

### install go-cache
```bash
go get github.com/patrickmn/go-cache
```