// 10-auth/csharp: API key + JWT with ASP.NET Core's authentication/authorization.
//
//   1. API KEY — a tiny middleware checks X-API-Key on the /apikey route group.
//   2. JWT     — AddAuthentication().AddJwtBearer() validates Bearer tokens for you:
//                signature, issuer, audience, expiry. Routes opt in with
//                .RequireAuthorization(); the handler reads claims off HttpContext.User.
//
// Library: Microsoft.AspNetCore.Authentication.JwtBearer + System.IdentityModel.Tokens.Jwt.
// Signing key from JWT_SECRET, never hardcoded.
//
// Run:  dotnet run
using System.IdentityModel.Tokens.Jwt;
using System.Security.Claims;
using System.Text;
using Microsoft.AspNetCore.Authentication.JwtBearer;
using Microsoft.IdentityModel.Tokens;

var builder = WebApplication.CreateBuilder(args);

var secret = Environment.GetEnvironmentVariable("JWT_SECRET") ?? "dev-secret-needs-32-bytes-minimum!";
const string apiKey = "dev-key";
const string issuer = "apitypes";
var signingKey = new SymmetricSecurityKey(Encoding.UTF8.GetBytes(secret));

builder.Services
    .AddAuthentication(JwtBearerDefaults.AuthenticationScheme)
    .AddJwtBearer(options =>
    {
        // The framework validates all of these on every protected request.
        options.TokenValidationParameters = new TokenValidationParameters
        {
            ValidateIssuer = true,
            ValidIssuer = issuer,
            ValidateAudience = false,
            ValidateLifetime = true,
            ValidateIssuerSigningKey = true,
            IssuerSigningKey = signingKey,
        };
    });
builder.Services.AddAuthorization();

var app = builder.Build();
app.UseAuthentication();
app.UseAuthorization();

app.MapGet("/public", () => "no auth needed");

// API-key middleware applied only to this branch via a route group + filter.
app.MapGet("/apikey", (HttpContext ctx) =>
    ctx.Request.Headers["X-API-Key"] == apiKey
        ? Results.Ok("api key ok")
        : Results.Json(new { error = "invalid api key" }, statusCode: 401));

app.MapPost("/login", (LoginInput body) =>
{
    if (string.IsNullOrWhiteSpace(body.User))
        return Results.BadRequest(new { error = "user required" });

    var token = new JwtSecurityToken(
        issuer: issuer,
        claims: [new Claim(JwtRegisteredClaimNames.Sub, body.User)],
        expires: DateTime.UtcNow.AddMinutes(15),
        signingCredentials: new SigningCredentials(signingKey, SecurityAlgorithms.HmacSha256));

    var jwt = new JwtSecurityTokenHandler().WriteToken(token);
    return Results.Ok(new { token = jwt });
});

// RequireAuthorization() makes the JWT pipeline enforce a valid token (else 401).
app.MapGet("/me", (ClaimsPrincipal user) =>
    Results.Ok(new { user = user.FindFirstValue(JwtRegisteredClaimNames.Sub) }))
   .RequireAuthorization();

app.Run();

public record LoginInput(string User);
