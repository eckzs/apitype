// 01-framework/csharp (ASP.NET Core): the SAME API as ../../00-std/csharp,
// rewritten with ASP.NET Core minimal APIs. The C# analogue of gin/FastAPI.
//
// Read this side by side with ../../00-std/csharp/Program.cs. Everything by hand
// there (the while-loop, method+path switch, JSON read/write, query parsing,
// validation, error envelopes) ASP.NET gives you declaratively.
//
// What ASP.NET gives you vs raw HttpListener:
//   HttpListener (00-std/csharp)         ASP.NET minimal API
//   ----------------------------------   ----------------------------------
//   while(GetContext) + if/else switch   app.MapGet / app.MapPost (routing table)
//   path["/vms/".Length..]               "/vms/{id}" -> string id parameter
//   req.QueryString["limit"] + TryParse  int? limit  (bound + parsed from query)
//   Deserialize(req.InputStream)         CreateVMInput input  (bound from body)
//   manual IsNullOrWhiteSpace / < 1      [Required]/[Range] data annotations
//   WriteJson helper you wrote           Results.Json / Results.Ok / Results.Created
//   WriteError envelope                  Results.NotFound / Results.UnprocessableEntity
//
// Run:  dotnet run --project 01-framework/csharp      then hit http://localhost:8080
using System.ComponentModel.DataAnnotations;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

// In-memory store. Same data as every other example in this repo.
var vms = new Dictionary<string, VM>
{
    ["vm-1"] = new("vm-1", "web", 2),
    ["vm-2"] = new("vm-2", "db", 4),
};

// GET /ping -> return an object; the framework serializes it to JSON for you.
app.MapGet("/ping", () => new { message = "pong" });

// GET /vms?limit=N
// `int? limit` is bound from the query string and parsed automatically; a
// non-integer value yields a 400 before this lambda runs. null = not provided.
app.MapGet("/vms", (int? limit) =>
{
    if (limit is < 0)
        return Results.BadRequest(new { error = "limit must be a non-negative integer" });

    var items = vms.Values.AsEnumerable();
    if (limit is int n)
        items = items.Take(n);
    return Results.Ok(items.ToList());
});

// POST /vms
// `CreateVMInput input` is bound + deserialized from the JSON body. We validate
// with DataAnnotations (the [Required]/[Range] attributes on the record below).
app.MapPost("/vms", (CreateVMInput input) =>
{
    var ctx = new ValidationContext(input);
    var errors = new List<ValidationResult>();
    if (!Validator.TryValidateObject(input, ctx, errors, validateAllProperties: true))
        return Results.UnprocessableEntity(new { error = errors[0].ErrorMessage });

    var vm = new VM($"vm-{vms.Count + 1}", input.Name!, input.Vcpus);
    vms[vm.Id] = vm;
    return Results.Created($"/vms/{vm.Id}", vm); // 201 + Location header
});

// GET /vms/{id} -> named route parameter, bound straight into the lambda arg.
app.MapGet("/vms/{id}", (string id) =>
    vms.TryGetValue(id, out var vm)
        ? Results.Ok(vm)
        : Results.NotFound(new { error = "vm not found" }));

app.Run("http://localhost:8080");

// Records live at the bottom: top-level statements must come before type decls.
record VM(string Id, string Name, int Vcpus);

// Validation now lives ON the type via attributes (gin's `binding` tags /
// pydantic's Field were the equivalents). Required ~ name must be present,
// Range(1, ...) ~ vcpus >= 1.
record CreateVMInput(
    [property: Required] string? Name,
    [property: Range(1, int.MaxValue, ErrorMessage = "vcpus must be >= 1")] int Vcpus);
