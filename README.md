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

### yang belum ada
- cmd\rest\main.go
- internal\dto\webhook_recieve_invoice.go
- pkg\database\database_query.go
- storage/product


### install timestamp
```bash
go get google.golang.org/protobuf/types/known/timestamppb
```