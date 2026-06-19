// 06-testing/csharp app: the SAME VM API, refactored into LAYERS so it can be tested.
//
//   - VmService : pure business logic (validation, id generation). No HTTP.
//                 -> fast UNIT tests, plain method calls. See ../tests.
//   - the minimal API: HTTP layer adapting requests <-> service.
//                 -> INTEGRATION tests through WebApplicationFactory. See ../tests.
//
// The `public partial class Program {}` at the bottom is the magic that lets
// WebApplicationFactory<Program> boot THIS app in-process for integration tests.
using ApiTypes.Testing;

var builder = WebApplication.CreateBuilder(args);
builder.Services.AddSingleton<VmService>();

var app = builder.Build();

app.MapPost("/vms", (CreateVMInput body, VmService svc) =>
{
    try
    {
        var vm = svc.Create(body);
        return Results.Created($"/vms/{vm.Id}", vm);
    }
    catch (ValidationException e)
    {
        return Results.UnprocessableEntity(new { error = e.Message });
    }
});

app.MapGet("/vms/{id}", (string id, VmService svc) =>
    svc.TryGet(id, out var vm)
        ? Results.Ok(vm)
        : Results.NotFound(new { error = "vm not found" }));

app.Run();

// Required so the test project can reference Program as the entry point type.
public partial class Program { }

namespace ApiTypes.Testing
{
    public record VM(string Id, string Name, int Vcpus);

    public record CreateVMInput(string Name, int Vcpus);

    // Thrown by the service on a broken business rule; the HTTP layer maps it to 422.
    public class ValidationException(string message) : Exception(message);

    // Business layer. Knows nothing about HTTP, so its tests are plain method calls.
    public class VmService
    {
        private readonly Dictionary<string, VM> _vms = new()
        {
            ["vm-1"] = new VM("vm-1", "web", 2),
        };

        public VM Create(CreateVMInput input)
        {
            if (string.IsNullOrWhiteSpace(input.Name))
                throw new ValidationException("name is required");
            if (input.Vcpus < 1)
                throw new ValidationException("vcpus must be >= 1");

            var vm = new VM($"vm-{_vms.Count + 1}", input.Name, input.Vcpus);
            _vms[vm.Id] = vm;
            return vm;
        }

        public bool TryGet(string id, out VM vm) => _vms.TryGetValue(id, out vm!);
    }
}
