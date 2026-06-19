// 13-grpc/csharp client: call the server using the SAME proto, compiled as a CLIENT.
//
// GrpcServices="Client" in client.csproj generates VMService.VMServiceClient. You
// create a channel to the server's address and call RPCs like async methods.
//
// Run (with the server up):  dotnet run
using ApiTypes.Grpc;
using Grpc.Net.Client;

// The server listens on https by default; adjust the port to match its launch URL.
using var channel = GrpcChannel.ForAddress("https://localhost:5001");
var client = new VMService.VMServiceClient(channel);

var created = await client.CreateVMAsync(new CreateVMRequest { Name = "cache", Vcpus = 3 });
Console.WriteLine($"created: {created.Id} ({created.Name}, {created.Vcpus} vcpus)");

var got = await client.GetVMAsync(new GetVMRequest { Id = created.Id });
Console.WriteLine($"fetched back: {got.Name}");
