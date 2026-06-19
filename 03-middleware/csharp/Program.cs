// 03-middleware/csharp: the same cross-cutting concerns as the Go/Python
// versions, written for ASP.NET Core. Middleware is registered with app.Use(...)
// and runs as a pipeline around the endpoints.
//
// Three pieces:
//   1. UseExceptionHandler — built-in recovery: any unhandled exception becomes
//                            a clean 500 envelope instead of a stack trace.
//   2. request-id + logging — a custom app.Use middleware that tags each request,
//                             echoes the header, and logs one structured line.
//                             ILogger scopes attach the request id to every log.
//   3. AddJsonConsole       — structured JSON logs out of the box (no extra dep).
//
// Run:  dotnet run --project 03-middleware/csharp
//   curl -i localhost:8080/ping     # X-Request-ID header + a JSON log line
//   curl localhost:8080/boom        # -> 500 from UseExceptionHandler
using System.Diagnostics;

var builder = WebApplication.CreateBuilder(args);
// Swap the default console logger for the structured JSON one.
builder.Logging.ClearProviders();
builder.Logging.AddJsonConsole();

var app = builder.Build();

// Recovery FIRST so it wraps everything downstream. Writes a consistent envelope.
app.UseExceptionHandler(handler => handler.Run(async ctx =>
{
    ctx.Response.StatusCode = StatusCodes.Status500InternalServerError;
    await ctx.Response.WriteAsJsonAsync(new { error = "internal server error" });
}));

// request-id + structured request logging.
app.Use(async (ctx, next) =>
{
    var rid = ctx.Request.Headers["X-Request-ID"].FirstOrDefault()
              ?? Guid.NewGuid().ToString("N")[..16];
    ctx.Response.Headers["X-Request-ID"] = rid;

    var logger = ctx.RequestServices.GetRequiredService<ILogger<Program>>();
    var start = Stopwatch.GetTimestamp();

    // A logging scope attaches request_id to every log emitted during the request.
    using (logger.BeginScope(new Dictionary<string, object> { ["request_id"] = rid }))
    {
        await next(); // run the rest of the pipeline + the endpoint
        var ms = Stopwatch.GetElapsedTime(start).TotalMilliseconds;
        // Named placeholders ({Method}, ...) keep the values as STRUCTURED fields,
        // not just interpolated text — that's the point of structured logging.
        logger.LogInformation("request {Method} {Path} {Status} {DurationMs}",
            ctx.Request.Method, ctx.Request.Path, ctx.Response.StatusCode, ms);
    }
});

app.MapGet("/ping", () => new { message = "pong" });
app.MapGet("/boom", () => { throw new Exception("something blew up"); }); // demo recovery

app.Run("http://localhost:8080");
