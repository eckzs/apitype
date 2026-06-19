// 13-grpc/go client: call the server using the SAME generated stubs.
//
// The client dials the server, wraps the connection in a typed stub, and calls RPCs
// like local methods — the transport, HTTP/2 and protobuf are invisible.
//
// Run (with the server already up):  go run ./13-grpc/go/client
package main

import (
	"context"
	"log"
	"time"

	"github.com/eckzs/apitypes/13-grpc/go/vmpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// insecure creds = no TLS, for local dev only. In prod use credentials.NewTLS.
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := vmpb.NewVMServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	created, err := client.CreateVM(ctx, &vmpb.CreateVMRequest{Name: "cache", Vcpus: 3})
	if err != nil {
		log.Fatalf("CreateVM: %v", err)
	}
	log.Printf("created: %s (%s, %d vcpus)", created.GetId(), created.GetName(), created.GetVcpus())

	got, err := client.GetVM(ctx, &vmpb.GetVMRequest{Id: created.GetId()})
	if err != nil {
		log.Fatalf("GetVM: %v", err)
	}
	log.Printf("fetched back: %s", got.GetName())
}
