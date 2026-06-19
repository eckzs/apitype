// 07-config/csharp: configuration the ASP.NET Core way — IConfiguration + IOptions.
//
// .NET layers config sources (appsettings.json -> appsettings.{Env}.json -> env vars
// -> CLI), later sources OVERRIDE earlier ones. You bind a section to a typed POCO
// and inject it as IOptions<T>. ValidateOnStart() makes missing/invalid values fail
// fast at boot — the same 12-factor principle as the Go and Python versions.
//
// Env vars use __ as the section separator: App__JwtSecret overrides App:JwtSecret.
//
// Run:  App__DatabaseUrl=postgres://... App__JwtSecret=dev dotnet run
using System.ComponentModel.DataAnnotations;

var builder = WebApplication.CreateBuilder(args);

// Bind the "App" config section to AppConfig, with DataAnnotations validation that
// runs at startup (not lazily on first use).
builder.Services
    .AddOptions<AppConfig>()
    .Bind(builder.Configuration.GetSection("App"))
    .ValidateDataAnnotations()
    .ValidateOnStart();

var app = builder.Build();

app.MapGet("/ping", () => "pong");

app.MapGet("/config", (Microsoft.Extensions.Options.IOptions<AppConfig> opts) =>
{
    var c = opts.Value;
    // JwtSecret is never returned in the clear.
    return Results.Ok(new
    {
        port = c.Port,
        databaseUrl = c.DatabaseUrl[..Math.Min(16, c.DatabaseUrl.Length)] + "…",
        jwtSecret = "***",
        requestTtlSeconds = c.RequestTtlSeconds,
    });
});

app.Run();

// Typed config POCO. [Required] fields make the app refuse to start if unset.
public class AppConfig
{
    public int Port { get; set; } = 8080;

    [Required]
    public string DatabaseUrl { get; set; } = "";

    [Required]
    public string JwtSecret { get; set; } = "";

    public int RequestTtlSeconds { get; set; } = 30;
}
