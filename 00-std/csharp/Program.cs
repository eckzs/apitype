// 00-std/csharp: HTTP requests & responses using ONLY the .NET base class library
// (System.Net.HttpListener + System.Text.Json). The C# parallel of ../go/main.go.
//
// Mental model if you come from other backends:
//   - HttpListener            ~ the raw server loop (Go's http.ListenAndServe)
//   - HttpListenerContext     ~ both `req` and `res` bundled (like gin.Context,
//                               but you get NO helpers — closer to the Go stdlib)
//   - context.Request         ~ HttpMethod, Url, InputStream (the body), QueryString
//   - context.Response        ~ StatusCode, Headers, OutputStream (the body you write)
//
// Key idea (same lesson as 00-std.go): no router, no auto JSON binding, no
// validation. You switch on method+path by hand, read the body stream yourself,
// and JsonSerializer everything. That's the point: see what ASP.NET hides from
// you (compare ../../01-framework/csharp).
//
// Run:  dotnet run --project 00-std/csharp      then hit http://localhost:8080
using System.Net;
using System.Text;
using System.Text.Json;

// Fake in-memory store. Dictionary<string, VM> ~ Go's map[string]VM.
var vms = new Dictionary<string, VM>
{
    ["vm-1"] = new("vm-1", "web", 2),
    ["vm-2"] = new("vm-2", "db", 4),
};

// camelCase so C# property `Vcpus` serializes as JSON `vcpus`.
var jsonOpts = new JsonSerializerOptions { PropertyNamingPolicy = JsonNamingPolicy.CamelCase };

// ---------------------------------------------------------------------------
// Helpers: you write these yourself (ASP.NET has Results.Json / Results.Ok).
// ---------------------------------------------------------------------------
async Task WriteJson(HttpListenerResponse res, int status, object body)
{
    res.StatusCode = status;
    res.ContentType = "application/json";
    var bytes = JsonSerializer.SerializeToUtf8Bytes(body, jsonOpts);
    res.ContentLength64 = bytes.Length;
    await res.OutputStream.WriteAsync(bytes);
    res.OutputStream.Close();
}

Task WriteError(HttpListenerResponse res, int status, string msg) =>
    WriteJson(res, status, new { error = msg });

// ---------------------------------------------------------------------------
// Server loop + manual routing (the switch a framework does for you).
// ---------------------------------------------------------------------------
var listener = new HttpListener();
listener.Prefixes.Add("http://localhost:8080/");
listener.Start();
Console.WriteLine("cs-std server on http://localhost:8080");

while (true)
{
    // GetContext blocks until a request arrives; handle it then loop.
    var ctx = await listener.GetContextAsync();
    var req = ctx.Request;
    var res = ctx.Response;
    var path = req.Url!.AbsolutePath;
    var method = req.HttpMethod;

    if (method == "GET" && path == "/ping")
    {
        await WriteJson(res, 200, new { message = "pong" });
    }
    else if (method == "GET" && path == "/vms")
    {
        // GET /vms?limit=N -> query params are strings and optional; parse yourself.
        int limit = vms.Count;
        var raw = req.QueryString["limit"];
        if (raw is not null)
        {
            if (!int.TryParse(raw, out limit) || limit < 0)
            {
                await WriteError(res, 400, "limit must be a non-negative integer");
                continue;
            }
        }
        await WriteJson(res, 200, vms.Values.Take(limit).ToList());
    }
    else if (method == "POST" && path == "/vms")
    {
        // POST /vms -> read the raw body stream, then deserialize + validate by hand.
        using var reader = new StreamReader(req.InputStream, Encoding.UTF8);
        var raw = await reader.ReadToEndAsync();
        CreateVMInput? input;
        try
        {
            input = JsonSerializer.Deserialize<CreateVMInput>(raw, jsonOpts);
        }
        catch (JsonException ex)
        {
            await WriteError(res, 400, "invalid JSON body: " + ex.Message);
            continue;
        }

        // Manual validation (ASP.NET + data annotations / MinimalApis do this for you).
        if (input is null || string.IsNullOrWhiteSpace(input.Name))
        {
            await WriteError(res, 422, "name is required");
            continue;
        }
        if (input.Vcpus < 1)
        {
            await WriteError(res, 422, "vcpus must be >= 1");
            continue;
        }

        var vm = new VM($"vm-{vms.Count + 1}", input.Name, input.Vcpus);
        vms[vm.Id] = vm;
        await WriteJson(res, 201, vm); // 201 Created
    }
    else if (method == "GET" && path.StartsWith("/vms/"))
    {
        // GET /vms/{id} -> path param via string slicing (no named params here).
        var id = path["/vms/".Length..];
        if (id.Length == 0 || id.Contains('/'))
        {
            await WriteError(res, 400, "expected /vms/{id}");
        }
        else if (vms.TryGetValue(id, out var vm))
        {
            await WriteJson(res, 200, vm);
        }
        else
        {
            await WriteError(res, 404, "vm not found");
        }
    }
    else
    {
        await WriteError(res, 404, "not found");
    }
}

// ---------------------------------------------------------------------------
// "Domain types". Declared at the bottom because top-level statements must
// precede any type declaration. JsonSerializer uses these property names; by
// default it PascalCases (Id, Name), so we opt into camelCase (jsonOpts above)
// to match the {"id","name","vcpus"} shape the other examples produce.
// ---------------------------------------------------------------------------
record VM(string Id, string Name, int Vcpus);
record CreateVMInput(string? Name, int Vcpus);
