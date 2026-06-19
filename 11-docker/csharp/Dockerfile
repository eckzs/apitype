# 11-docker/csharp: multi-stage build with the SDK image to build, the aspnet
# runtime image to run.
#
# `dotnet publish` produces a self-contained-ish app folder; we copy it into the
# smaller aspnet runtime image (no SDK, no compiler). The chiseled/non-root tags
# trim the base further.
#
# Build & run:
#   docker build -t vmapi-cs 11-docker/csharp
#   docker run -p 8080:8080 vmapi-cs

# ---- stage 1: build & publish ----
FROM mcr.microsoft.com/dotnet/sdk:10.0 AS build
WORKDIR /src

# Restore first so the layer caches until the csproj changes.
COPY *.csproj .
RUN dotnet restore

COPY . .
RUN dotnet publish -c Release -o /out

# ---- stage 2: runtime ----
FROM mcr.microsoft.com/dotnet/aspnet:10.0
WORKDIR /app
COPY --from=build /out .

# Kestrel binds to this URL; 0.0.0.0 makes it reachable from outside the container.
ENV ASPNETCORE_URLS=http://0.0.0.0:8080
EXPOSE 8080

# The aspnet image ships a non-root 'app' user.
USER app
ENTRYPOINT ["dotnet", "docker.dll"]
