// 13-grpc/go server: implement the VMService defined in ../../proto/vm.proto.
//
// First generate the Go stubs from the proto (run from the repo root):
//   protoc --go_out=. --go_opt=module=github.com/eckzs/apitypes \
//          --go-grpc_out=. --go-grpc_opt=module=github.com/eckzs/apitypes \
//          13-grpc/proto/vm.proto
// That writes vmpb/vm.pb.go (messages) + vmpb/vm_grpc.pb.go (service interfaces).
//
// You implement the generated VMServiceServer interface, register it, and serve on a
// TCP port. The framework handles HTTP/2, protobuf (de)serialization and routing.
//
// Run:  go run ./13-grpc/go/server
package main

import (
	"context"
	"log"
	"net"
	"strconv"
	"sync"

	"github.com/eckzs/apitypes/13-grpc/go/vmpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// server implements vmpb.VMServiceServer. The embedded Unimplemented struct gives
// forward-compatible defaults for any RPC we haven't written yet.
type server struct {
	vmpb.UnimplementedVMServiceServer
	mu  sync.Mutex
	vms map[string]*vmpb.VM
}

func newServer() *server {
	return &server{vms: map[string]*vmpb.VM{
		"vm-1": {Id: "vm-1", Name: "web", Vcpus: 2},
	}}
}

func (s *server) CreateVM(ctx context.Context, req *vmpb.CreateVMRequest) (*vmpb.VM, error) {
	// gRPC errors carry a CODE (the cross-language equivalent of HTTP status):
	// InvalidArgument ~ 400/422, NotFound ~ 404.
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetVcpus() < 1 {
		return nil, status.Error(codes.InvalidArgument, "vcpus must be >= 1")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	vm := &vmpb.VM{
		Id:    "vm-" + strconv.Itoa(len(s.vms)+1),
		Name:  req.GetName(),
		Vcpus: req.GetVcpus(),
	}
	s.vms[vm.Id] = vm
	return vm, nil
}

func (s *server) GetVM(ctx context.Context, req *vmpb.GetVMRequest) (*vmpb.VM, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	vm, ok := s.vms[req.GetId()]
	if !ok {
		return nil, status.Error(codes.NotFound, "vm not found")
	}
	return vm, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	vmpb.RegisterVMServiceServer(grpcServer, newServer())

	log.Println("gRPC server on :50051")
	log.Fatal(grpcServer.Serve(lis))
}
