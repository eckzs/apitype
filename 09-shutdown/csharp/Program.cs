// 09-shutdown/csharp: graceful shutdown with the ASP.NET Core host.
//
// The Generic Host handles SIGTERM/SIGINT for you: on signal it stops accepting new
// requests and waits up to ShutdownTimeout for in-flight ones to finish before
// disposing services. You hook the lifecycle two ways:
//   - IHostApplicationLifetime callbacks (ApplicationStopping/Stopped) for ad-hoc work.
//   - IHostedService.StopAsync for resource cleanup that lives with a component.
// Both receive a CancellationToken tied to the shutdown deadline.
//
// This mirrors Go's srv.Shutdown(ctx) and Python's lifespan teardown.
//
// Run:  dotnet run   then Ctrl+C and watch the stopping/stopped logs.
var builder = WebApplication.CreateBuilder(args);

// Bound how long to wait for in-flight requests before forcing exit (default 30s).
builder.Services.Configure<HostOptions>(o => o.ShutdownTimeout = TimeSpan.FromSeconds(10));

builder.Services.AddHostedService<ResourceCleanup>();

var app = builder.Build();

var lifetime = app.Services.GetRequiredService<IHostApplicationLifetime>();
lifetime.ApplicationStopping.Register(() => app.Logger.LogInformation("shutting down…"));
lifetime.ApplicationStopped.Register(() => app.Logger.LogInformation("stopped cleanly"));

app.MapGet("/ping", () => "pong");

// Slow request: the host waits for this (within the grace window) before exiting.
app.MapGet("/slow", async (CancellationToken ct) =>
{
    await Task.Delay(TimeSpan.FromSeconds(5), ct);
    return "done";
});

app.Run();

// A hosted service whose StopAsync is the place to release pools/clients on shutdown.
public class ResourceCleanup(ILogger<ResourceCleanup> log) : IHostedService
{
    public Task StartAsync(CancellationToken ct)
    {
        log.LogInformation("startup: resources acquired");
        return Task.CompletedTask;
    }

    public Task StopAsync(CancellationToken ct)
    {
        log.LogInformation("shutdown: closing resources…");
        // e.g. await dataSource.DisposeAsync(); await redis.CloseAsync();
        return Task.CompletedTask;
    }
}
