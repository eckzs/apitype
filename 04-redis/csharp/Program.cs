// 04-redis/csharp: cache-aside caching with Redis (StackExchange.Redis), same
// pattern as the Go/Python versions. Check the cache; on a miss read the store
// and write the result back with a TTL. X-Cache: HIT/MISS shows it working.
//
// Setup:  docker compose -f 04-redis/docker-compose.yml up -d
// Run:    dotnet run --project 04-redis/csharp
//   curl -i localhost:8080/vms/vm-1   # X-Cache: MISS
//   curl -i localhost:8080/vms/vm-1   # X-Cache: HIT
using System.Text.Json;
using StackExchange.Redis;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

var redisAddr = Environment.GetEnvironmentVariable("REDIS_ADDR") ?? "localhost:6379";
var redis = await ConnectionMultiplexer.ConnectAsync(redisAddr);
var cache = redis.GetDatabase();
var ttl = TimeSpan.FromSeconds(30);

// Serialize with web defaults (camelCase) so HIT and MISS return identical JSON.
var jsonOpts = new JsonSerializerOptions(JsonSerializerDefaults.Web);

// Backing store: stands in for a slow database.
var vms = new Dictionary<string, VM>
{
    ["vm-1"] = new("vm-1", "web", 2),
    ["vm-2"] = new("vm-2", "db", 4),
};

app.MapGet("/vms/{id}", async (string id, HttpContext ctx) =>
{
    var key = $"vm:{id}";

    // 1) Cache lookup. RedisValue.HasValue is false on a miss (no exception).
    var cached = await cache.StringGetAsync(key);
    if (cached.HasValue)
    {
        ctx.Response.Headers["X-Cache"] = "HIT";
        return Results.Content(cached!, "application/json"); // serve raw cached JSON
    }

    // 2) MISS: read the real store.
    if (!vms.TryGetValue(id, out var vm))
        return Results.NotFound(new { error = "vm not found" });

    // 3) Populate the cache with a TTL, then respond with the same bytes.
    var body = JsonSerializer.Serialize(vm, jsonOpts);
    await cache.StringSetAsync(key, body, ttl);
    ctx.Response.Headers["X-Cache"] = "MISS";
    return Results.Content(body, "application/json");
});

app.Run("http://localhost:8080");

record VM(string Id, string Name, int Vcpus);
