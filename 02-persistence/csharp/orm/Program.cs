// 02-persistence/csharp/orm: the SAME VM API again, Postgres via EF Core (the
// ORM). Read side by side with ../raw to see what EF Core automates.
//
//   raw (../raw)                          EF Core (this file)
//   ------------------------------------  ------------------------------------
//   write SQL strings by hand             LINQ: db.Vms.OrderBy(...).Take(n)
//   reader.GetString(0) by column index   entities map columns <-> properties
//   "... RETURNING id" by hand            SaveChanges reads the generated id back
//   reader.ReadAsync() false -> 404       db.Vms.FindAsync(id) -> null -> 404
//
// Tradeoff: less SQL, but the generated queries are hidden and can surprise you
// (N+1, accidental table scans). For hot paths you still drop to raw SQL.
//
// AppDb is registered in DI and injected per-request into each handler (the
// `AppDb db` parameter); EF Core scopes one DbContext to each request.
//
// Setup:  docker compose -f 02-persistence/docker-compose.yml up -d --wait
// Run:    dotnet run --project 02-persistence/csharp/orm
using System.ComponentModel.DataAnnotations;
using Microsoft.EntityFrameworkCore;

var builder = WebApplication.CreateBuilder(args);

var url = Environment.GetEnvironmentVariable("DATABASE_URL")
          ?? "postgres://api:secret@localhost:5432/apitypes";
builder.Services.AddDbContext<AppDb>(o => o.UseNpgsql(ToConnString(url)));

var app = builder.Build();

app.MapGet("/ping", () => new { message = "pong" });

app.MapGet("/vms", async (int? limit, AppDb db) =>
{
    if (limit is < 0)
        return Results.BadRequest(new { error = "limit must be a non-negative integer" });

    IQueryable<VM> q = db.Vms.OrderBy(v => v.Id);
    if (limit is int n)
        q = q.Take(n);
    return Results.Ok(await q.ToListAsync());
});

app.MapPost("/vms", async (CreateVMInput input, AppDb db) =>
{
    var ctx = new ValidationContext(input);
    var errors = new List<ValidationResult>();
    if (!Validator.TryValidateObject(input, ctx, errors, validateAllProperties: true))
        return Results.UnprocessableEntity(new { error = errors[0].ErrorMessage });

    var vm = new VM { Name = input.Name!, Vcpus = input.Vcpus }; // no Id: DB provides it
    db.Vms.Add(vm);
    await db.SaveChangesAsync(); // INSERT + read the generated id back into vm.Id
    return Results.Created($"/vms/{vm.Id}", vm);
});

app.MapGet("/vms/{id}", async (string id, AppDb db) =>
{
    var vm = await db.Vms.FindAsync(id); // primary-key lookup
    return vm is null
        ? Results.NotFound(new { error = "vm not found" })
        : Results.Ok(vm);
});

app.Run("http://localhost:8080");

static string ToConnString(string url)
{
    var uri = new Uri(url);
    var creds = uri.UserInfo.Split(':', 2);
    return new Npgsql.NpgsqlConnectionStringBuilder
    {
        Host = uri.Host,
        Port = uri.Port,
        Username = creds[0],
        Password = creds.Length > 1 ? creds[1] : "",
        Database = uri.AbsolutePath.TrimStart('/'),
    }.ConnectionString;
}

// The DbContext: EF Core's session. The fluent config in OnModelCreating maps
// the entity to the exact table/columns schema.sql created, and declares that
// the DB generates the id (so EF omits it on INSERT and reads it back).
class AppDb(DbContextOptions<AppDb> options) : DbContext(options)
{
    public DbSet<VM> Vms => Set<VM>();

    protected override void OnModelCreating(ModelBuilder mb)
    {
        var e = mb.Entity<VM>();
        e.ToTable("vms");
        e.HasKey(v => v.Id);
        e.Property(v => v.Id).HasColumnName("id")
            .HasDefaultValueSql("'vm-' || nextval('vm_id_seq')")
            .ValueGeneratedOnAdd();
        e.Property(v => v.Name).HasColumnName("name");
        e.Property(v => v.Vcpus).HasColumnName("vcpus");
    }
}

// Storage entity (mutable, EF needs settable properties). Kept separate from the
// input DTO below — clients never set the id.
class VM
{
    public string Id { get; set; } = "";
    public string Name { get; set; } = "";
    public int Vcpus { get; set; }
}

record CreateVMInput(
    [property: Required] string? Name,
    [property: Range(1, int.MaxValue, ErrorMessage = "vcpus must be >= 1")] int Vcpus);
