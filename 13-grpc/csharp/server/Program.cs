// 13-grpc/csharp server: implement VMService from ../../proto/vm.proto.
//
// In .NET there's NO manual codegen step: the <Protobuf> item in server.csproj makes
// MSBuild compile the proto into C# at BUILD time. You just subclass the generated
// VMService.VMServiceBase and override the RPC methods.
//
// gRPC runs over Kestrel's HTTP/2, wired up with AddGrpc()/MapGrpcService().
//
// Run:  dotnet run
using ApiTypes.Grpc;
using Grpc.Core;

var builder = WebApplication.CreateBuilder(args);
builder.Services.AddGrpc();

var app = builder.Build();
app.MapGrpcService<VMServiceImpl>();
app.MapGet("/", () => "gRPC server — use a gRPC client on :5000/:5001");
app.Run();

// VMServiceBase is generated from the proto's `service VMService`.
public class VMServiceImpl : VMService.VMServiceBase
{
    private readonly Dictionary<string, VM> _vms = new()
    {
        ["vm-1"] = new VM { Id = "vm-1", Name = "web", Vcpus = 2 },
    };

    public override Task<VM> CreateVM(CreateVMRequest request, ServerCallContext context)
    {
        // RpcException carries a StatusCode — the gRPC cross-language status.
        if (string.IsNullOrEmpty(request.Name))
            throw new RpcException(new Status(StatusCode.InvalidArgument, "name is required"));
        if (request.Vcpus < 1)
            throw new RpcException(new Status(StatusCode.InvalidArgument, "vcpus must be >= 1"));

        var vm = new VM { Id = $"vm-{_vms.Count + 1}", Name = request.Name, Vcpus = request.Vcpus };
        _vms[vm.Id] = vm;
        return Task.FromResult(vm);
    }

    public override Task<VM> GetVM(GetVMRequest request, ServerCallContext context)
    {
        if (!_vms.TryGetValue(request.Id, out var vm))
            throw new RpcException(new Status(StatusCode.NotFound, "vm not found"));
        return Task.FromResult(vm);
    }
}
