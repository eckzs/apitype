# 11-docker/python: multi-stage build on the slim base image.
#
# Python can't ship a single static binary like Go, so the goal is a LEAN runtime:
# install deps into a venv in the build stage, copy that venv into a fresh slim
# image, and run as a non-root user. We avoid the full `python` image (~1GB) in
# favour of `slim` (~150MB).
#
# Build & run:
#   docker build -t vmapi-py 11-docker/python
#   docker run -p 8080:8080 vmapi-py

# ---- stage 1: build deps into a venv ----
FROM python:3.14-slim AS build
WORKDIR /app

# Build wheels into an isolated venv we can copy wholesale into the runtime stage.
RUN python -m venv /venv
ENV PATH="/venv/bin:$PATH"

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# ---- stage 2: runtime ----
FROM python:3.14-slim
WORKDIR /app

# Copy the ready-built venv; no pip/compiler needed at runtime.
COPY --from=build /venv /venv
ENV PATH="/venv/bin:$PATH"
ENV PORT=8080

COPY main.py .

# Run as an unprivileged user.
RUN useradd --create-home appuser
USER appuser

EXPOSE 8080
# Bind 0.0.0.0 so the port is reachable from outside the container.
CMD ["sh", "-c", "uvicorn main:app --host 0.0.0.0 --port ${PORT}"]
