// 02-persistence/csharp/raw: the SAME VM API as 01-framework/csharp (ASP.NET),
// but the in-memory dictionary is replaced by Postgres accessed with Npgsql
// ADO.NET and HAND-WRITTEN SQL — no ORM. Compare with ../orm (EF Core).
//
// The HTTP layer is identical to the ASP.NET example; only the storage changed.
// Persistence concepts to learn here:
//   - NpgsqlDataSource    the pooled, thread-safe entry point (reuses connections
//                         instead of opening one per request).
//   - $1, $2 parameters   PARAMETERIZED queries: values are sent apart from the
//                         SQL text, so user input can't become SQL (no injection).
//   - RETURNING           read the DB-generated id back in the INSERT round-trip.
//   - reader.ReadAsync()  false on the first read => no row => 404.
//
// Setup:  docker compose -f 02-persistence/docker-compose.yml up -d --wait
// Run:    dotnet run --project 02-persistence/csharp/raw
using System.ComponentModel.DataAnnotations;
using Npgsql;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

var url = Environment.GetEnvironmentVariable("DATABASE_URL")
          ?? "postgres://api:secret@localhost:5432/apitypes";

// One data source for the whole app; it owns the connection pool.
await using var dataSource = NpgsqlDataSource.Create(ToConnString(url));

app.MapGet("/ping", () => new { message = "pong" });

// GET /vms?limit=N  -> pass DBNull when no limit so Postgres reads LIMIT NULL
// ("no limit"); one query handles both cases.
app.MapGet("/vms", async (int? limit) =>
{
    if (limit is < 0)
        return Results.BadRequest(new { error = "limit must be a non-negative integer" });

    await using var cmd = dataSource.CreateCommand(
        "SELECT id, name, vcpus FROM vms ORDER BY id LIMIT $1");
    cmd.Parameters.AddWithValue(limit.HasValue ? limit.Value : DBNull.Value);

    var list = new List<VM>();
    await using var reader = await cmd.ExecuteReaderAsync();
    while (await reader.ReadAsync())
        list.Add(new VM(reader.GetString(0), reader.GetString(1), reader.GetInt32(2)));
    return Results.Ok(list);
});

// POST /vms  -> no id sent; the DB sequence generates it and RETURNING gives it back.
app.MapPost("/vms", async (CreateVMInput input) =>
{
    var ctx = new ValidationContext(input);
    var errors = new List<ValidationResult>();
    if (!Validator.TryValidateObject(input, ctx, errors, validateAllProperties: true))
        return Results.UnprocessableEntity(new { error = errors[0].ErrorMessage });

    await using var cmd = dataSource.CreateCommand(
        "INSERT INTO vms (name, vcpus) VALUES ($1, $2) RETURNING id, name, vcpus");
    cmd.Parameters.AddWithValue(input.Name!);
    cmd.Parameters.AddWithValue(input.Vcpus);

    await using var reader = await cmd.ExecuteReaderAsync();
    await reader.ReadAsync();
    var vm = new VM(reader.GetString(0), reader.GetString(1), reader.GetInt32(2));
    return Results.Created($"/vms/{vm.Id}", vm);
});

app.MapGet("/vms/{id}", async (string id) =>
{
    await using var cmd = dataSource.CreateCommand(
        "SELECT id, name, vcpus FROM vms WHERE id = $1");
    cmd.Parameters.AddWithValue(id);

    await using var reader = await cmd.ExecuteReaderAsync();
    if (!await reader.ReadAsync())
        return Results.NotFound(new { error = "vm not found" });
    var vm = new VM(reader.GetString(0), reader.GetString(1), reader.GetInt32(2));
    return Results.Ok(vm);
});

app.Run("http://localhost:8080");

// Npgsql wants a key=value connection string, not a postgres:// URL. Convert it
// so the same DATABASE_URL works across every language in this repo.
static string ToConnString(string url)
{
    var uri = new Uri(url);
    var creds = uri.UserInfo.Split(':', 2);
    return new NpgsqlConnectionStringBuilder
    {
        Host = uri.Host,
        Port = uri.Port,
        Username = creds[0],
        Password = creds.Length > 1 ? creds[1] : "",
        Database = uri.AbsolutePath.TrimStart('/'),
    }.ConnectionString;
}

record VM(string Id, string Name, int Vcpus);

record CreateVMInput(
    [property: Required] string? Name,
    [property: Range(1, int.MaxValue, ErrorMessage = "vcpus must be >= 1")] int Vcpus);
