# Example Go 1.21 API

> ⚠️ **This repo contains intentional vulnerabilities and fake secrets for security scanner testing. DO NOT use in production.**

## Stack
- **Framework:** net/http (stdlib)
- **Go:** 1.21
- **Build:** Go modules

## Endpoints
| Method | Path | Response |
|--------|------|----------|
| GET | `/` | `{"message":"hello","framework":"net/http (stdlib)","version":"stdlib","go_version":"go1.21","greeting":"hi"}` |
| GET | `/health` | `{"status":"UP"}` |

## Run
```bash
go run .
```

## Docker
```bash
docker build -t example-go-1.21 .
docker run -p 8080:8080 example-go-1.21
```

## Intentional Vulnerabilities
- dgrijalva/jwt-go v3.2.0 (unmaintained, CVE-2020-26160)
- golang.org/x/crypto v0.7.0 (multiple CVEs)
- golang.org/x/text v0.8.0 (CVEs)
- golang.org/x/net v0.8.0 (CVEs)
- Alpine 3.17 base image (EOL)

## Intentional Secrets
- GCP service account JSON key
- MongoDB connection URI with credentials
- NPM token
