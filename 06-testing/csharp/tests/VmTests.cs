// UNIT tests (VmService) + INTEGRATION tests (WebApplicationFactory), the xUnit way.
//
// xUnit is the most-used .NET test framework: [Fact] = one case, [Theory]+[InlineData]
// = parametrized (the table-driven equivalent). WebApplicationFactory<Program> boots
// the REAL app in-memory and hands you an HttpClient that never touches a socket —
// the .NET analogue of Go's httptest and FastAPI's TestClient.
//
// Run:  dotnet test 06-testing/csharp/tests
using System.Net;
using System.Net.Http.Json;
using ApiTypes.Testing;
using Microsoft.AspNetCore.Mvc.Testing;
using Xunit;

public class VmServiceTests
{
    // ---- UNIT: exercise the service in isolation, no HTTP ----

    [Theory]
    [InlineData("web", 2, true)]    // valid
    [InlineData("", 2, false)]      // empty name
    [InlineData("   ", 2, false)]   // blank name
    [InlineData("web", 0, false)]   // zero vcpus
    public void Create(string name, int vcpus, bool ok)
    {
        var svc = new VmService(); // fresh state per case -> tests stay independent

        if (!ok)
        {
            Assert.Throws<ValidationException>(() => svc.Create(new CreateVMInput(name, vcpus)));
            return;
        }

        var vm = svc.Create(new CreateVMInput(name, vcpus));
        Assert.NotEmpty(vm.Id);
        Assert.Equal(name, vm.Name);
        Assert.Equal(vcpus, vm.Vcpus);
    }

    [Fact]
    public void Get()
    {
        var svc = new VmService();
        Assert.False(svc.TryGet("missing", out _));

        Assert.True(svc.TryGet("vm-1", out var vm)); // seeded in the service
        Assert.Equal("web", vm.Name);
    }
}

// INTEGRATION: drive the real app through an in-memory HttpClient.
public class VmApiTests : IClassFixture<WebApplicationFactory<Program>>
{
    private readonly HttpClient _client;

    public VmApiTests(WebApplicationFactory<Program> factory) => _client = factory.CreateClient();

    [Fact]
    public async Task CreateThenGet()
    {
        var res = await _client.PostAsJsonAsync("/vms", new { name = "cache", vcpus = 3 });
        Assert.Equal(HttpStatusCode.Created, res.StatusCode);
        var created = await res.Content.ReadFromJsonAsync<VM>();
        Assert.Equal("cache", created!.Name);

        var res2 = await _client.GetAsync($"/vms/{created.Id}");
        Assert.Equal(HttpStatusCode.OK, res2.StatusCode);
    }

    [Fact]
    public async Task CreateValidationError()
    {
        var res = await _client.PostAsJsonAsync("/vms", new { name = "x", vcpus = 0 });
        Assert.Equal(HttpStatusCode.UnprocessableEntity, res.StatusCode);
    }

    [Fact]
    public async Task GetNotFound()
    {
        var res = await _client.GetAsync("/vms/nope");
        Assert.Equal(HttpStatusCode.NotFound, res.StatusCode);
    }
}
