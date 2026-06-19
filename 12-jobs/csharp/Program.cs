// 12-jobs/csharp: background worker + Redis queue with IHostedService/BackgroundService.
//
// Same pattern as Go/Python: POST /jobs pushes a job (returns 202); a long-running
// BackgroundService pops jobs and processes them off the request path.
//
// BackgroundService is the idiomatic .NET way to run continuous background work
// inside the host — it starts with the app and stops gracefully on shutdown via the
// stoppingToken. The Redis client (StackExchange.Redis) is a singleton shared by the
// API and the worker.
//
// Run:  docker compose -f 04-redis/docker-compose.yml up -d
//       dotnet run
//       curl -XPOST localhost:8080/jobs -d '{"email":"a@b.com"}'
using System.Text.Json;
using StackExchange.Redis;

const string queueKey = "jobs";

var builder = WebApplication.CreateBuilder(args);

var redisConn = Environment.GetEnvironmentVariable("REDIS_ADDR") ?? "localhost:6379";
builder.Services.AddSingleton<IConnectionMultiplexer>(
    ConnectionMultiplexer.Connect(redisConn));
builder.Services.AddHostedService<JobWorker>();

var app = builder.Build();

app.MapPost("/jobs", async (Job job, IConnectionMultiplexer redis) =>
{
    if (string.IsNullOrWhiteSpace(job.Email))
        return Results.BadRequest(new { error = "email required" });

    // LPUSH and return immediately; the client doesn't wait for processing.
    await redis.GetDatabase().ListLeftPushAsync(queueKey, JsonSerializer.Serialize(job));
    return Results.Accepted(value: new { status = "queued" }); // 202
});

app.Run();

public record Job(string Email);

// Continuously drains the queue until the host shuts down.
public class JobWorker(IConnectionMultiplexer redis, ILogger<JobWorker> log) : BackgroundService
{
    private const string QueueKey = "jobs";

    protected override async Task ExecuteAsync(CancellationToken stoppingToken)
    {
        var db = redis.GetDatabase();
        while (!stoppingToken.IsCancellationRequested)
        {
            // StackExchange.Redis has no blocking BRPOP; poll the right end and sleep
            // briefly when empty. (For heavy queues, prefer Redis Streams + consumer
            // groups, which support blocking reads and acknowledgements.)
            var value = await db.ListRightPopAsync(QueueKey);
            if (value.IsNull)
            {
                await Task.Delay(500, stoppingToken);
                continue;
            }

            var job = JsonSerializer.Deserialize<Job>(value!);
            if (job is not null)
                await Process(job);
        }
    }

    private async Task Process(Job job)
    {
        log.LogInformation("worker: sending email to {Email}…", job.Email);
        await Task.Delay(TimeSpan.FromSeconds(2)); // pretend slow work
        log.LogInformation("worker: done {Email}", job.Email);
    }
}
