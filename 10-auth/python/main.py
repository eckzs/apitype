# 10-auth/python: API key + JWT with FastAPI's dependency-injection security model.
#
# In FastAPI, auth is a DEPENDENCY: you declare `user = Depends(require_jwt)` on a
# route and FastAPI runs the check before the handler, returning 401 itself if it
# raises. This replaces Go's wrapping middleware with composable functions.
#
#   1. API KEY — APIKeyHeader extracts X-API-Key; the dependency compares it.
#   2. JWT     — POST /login signs a token with PyJWT; require_jwt verifies it and
#                returns the subject, which the handler receives as an argument.
#
# Library: PyJWT (the standard). Secret from JWT_SECRET, never hardcoded.
#
# Run:  uvicorn main:app
import os
import time

import jwt
from fastapi import Depends, FastAPI, HTTPException
from fastapi.security import APIKeyHeader, HTTPAuthorizationCredentials, HTTPBearer
from pydantic import BaseModel

JWT_SECRET = os.getenv("JWT_SECRET", "dev-secret")
JWT_ALG = "HS256"
API_KEY = "dev-key"

app = FastAPI()

# These declare the auth schemes; FastAPI also documents them in /docs.
api_key_header = APIKeyHeader(name="X-API-Key", auto_error=False)
bearer = HTTPBearer(auto_error=False)


def require_api_key(key: str | None = Depends(api_key_header)) -> None:
    if key != API_KEY:
        raise HTTPException(status_code=401, detail="invalid api key")


def require_jwt(creds: HTTPAuthorizationCredentials | None = Depends(bearer)) -> str:
    if creds is None:
        raise HTTPException(status_code=401, detail="missing token")
    try:
        # decode verifies BOTH the signature and exp, pinned to our algorithm.
        payload = jwt.decode(creds.credentials, JWT_SECRET, algorithms=[JWT_ALG])
    except jwt.PyJWTError:
        raise HTTPException(status_code=401, detail="invalid token")
    return payload["sub"]


class LoginInput(BaseModel):
    user: str


@app.get("/public")
def public():
    return "no auth needed"


@app.get("/apikey", dependencies=[Depends(require_api_key)])
def apikey():
    return "api key ok"


@app.post("/login")
def login(body: LoginInput):
    now = int(time.time())
    claims = {"sub": body.user, "iat": now, "exp": now + 15 * 60}  # 15-minute token
    token = jwt.encode(claims, JWT_SECRET, algorithm=JWT_ALG)
    return {"token": token}


@app.get("/me")
def me(user: str = Depends(require_jwt)):
    return {"user": user}
