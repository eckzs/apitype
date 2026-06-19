// Minimal ASP.NET Core app so the Dockerfile has something to run.
var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();
app.MapGet("/ping", () => "pong");
app.Run();
