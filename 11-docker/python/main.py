# Minimal FastAPI app so the Dockerfile has something to run.
from fastapi import FastAPI

app = FastAPI()


@app.get("/ping")
def ping():
    return "pong"
