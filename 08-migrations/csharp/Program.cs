// 08-migrations/csharp: apply EF Core migrations at startup.
//
// db.Database.Migrate() applies any pending migrations on boot — the in-process
// equivalent of the Go example. (In CI you'd run `dotnet ef database update`
// instead; auto-migrating on startup is fine for a single-instance learning app but
// risky with many replicas racing — there you gate it behind a one-shot job.)
//
// The DESIGN-TIME factory below lets `dotnet ef` build an AppDb without running the
// web host, so `dotnet ef migrations add` works from the CLI.
//
// Run:  DATABASE_URL=postgres://api:secret@localhost:5432/apitypes dotnet run
using ApiTypes.Migrations;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Design;

var builder = WebApplication.CreateBuilder(args);

var dsn = Environment.GetEnvironmentVariable("DATABASE_URL")
          ?? throw new InvalidOperationException("missing DATABASE_URL");

builder.Services.AddDbContext<AppDb>(o => o.UseNpgsql(ToConnString(dsn)));

var app = builder.Build();

// Apply migrations before serving traffic.
using (var scope = app.Services.CreateScope())
{
    scope.ServiceProvider.GetRequiredService<AppDb>().Database.Migrate();
}

app.MapGet("/ping", () => "pong");
app.Run();

// Convert a postgres:// URL into the key=value form Npgsql expects.
static string ToConnString(string url)
{
    var u = new Uri(url);
    var userInfo = u.UserInfo.Split(':', 2);
    return $"Host={u.Host};Port={(u.Port == -1 ? 5432 : u.Port)};" +
           $"Database={u.AbsolutePath.TrimStart('/')};" +
           $"Username={userInfo[0]};Password={(userInfo.Length > 1 ? userInfo[1] : "")}";
}

// Used ONLY by `dotnet ef` at design time to instantiate AppDb outside the host.
public class AppDbFactory : IDesignTimeDbContextFactory<AppDb>
{
    public AppDb CreateDbContext(string[] args)
    {
        var dsn = Environment.GetEnvironmentVariable("DATABASE_URL")
                  ?? "Host=localhost;Database=apitypes;Username=api;Password=secret";
        var options = new DbContextOptionsBuilder<AppDb>().UseNpgsql(dsn).Options;
        return new AppDb(options);
    }
}
