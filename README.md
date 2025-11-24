**Keycloak Auth Service**

Lightweight authentication service using Keycloak, JWT and MongoDB. This service provides endpoints to register, login and fetch user profile information. It includes Swagger docs and integrates with a Keycloak server for identity management.

**Repository**: `go-keycloak-auth-service`

**Features**
- **Auth**: Register and login endpoints with Keycloak-backed authentication.
- **Protected routes**: JWT validation via middleware for protected endpoints.
- **Storage**: Uses MongoDB for user records.
- **Docs**: Swagger UI available at `/swagger`.

**Prerequisites**
- **Go**: version 1.20+ recommended.
- **Docker & Docker Compose**: for running the full stack (Keycloak + DB + service).
- **(Optional)** Keycloak instance if you want to connect to an external identity provider.

**Quick Start (docker-compose)**
1. Start the full stack (Keycloak, Postgres, MongoDB, service):

```bash
docker-compose up --build
```

2. Health check: `http://localhost:8080/health` should return a JSON status.

Notes:
- `docker-compose.yml` exposes the service on port `8080` (container port `8080`).
- Keycloak is available at `http://localhost:8180` (container mapped from 8080).

**Quick Start (local development)**
1. Set environment variables (defaults are provided in code):

```bash
export SERVER_PORT=8080
export MONGO_URI="mongodb://admin:admin_password@localhost:27017"
export MONGO_DB=auth_db
export KEYCLOAK_URL="http://localhost:8180"
export KEYCLOAK_REALM=master
export KEYCLOAK_CLIENT=auth-service
export KEYCLOAK_SECRET=""
```

2. Run the service locally:

```bash
go run ./cmd/api
```

3. Visit Swagger UI at `http://localhost:8080/swagger/index.html`.

**Configuration**
- **Environment variables** (defaults shown in code `internal/config/config.go`):
  - **`SERVER_PORT`**: port the service listens on (default `8080`).
  - **`MONGO_URI`**: MongoDB connection string (default `mongodb://admin:admin_password@mongodb:27017`).
  - **`MONGO_DB`**: MongoDB database name (default `auth_db`).
  - **`KEYCLOAK_URL`**: Keycloak base URL (default `http://keycloak:8080`).
  - **`KEYCLOAK_REALM`**: Keycloak realm name (default `master`).
  - **`KEYCLOAK_CLIENT`**: Keycloak client id (default `auth-service`).
  - **`KEYCLOAK_SECRET`**: Keycloak client secret (default empty).

**API Endpoints (high level)**
- `GET /health` : Simple health check.
- `GET /swagger/*any` : Swagger UI and docs.
- `POST /api/v1/auth/register` : Register a new user (body depends on implementation).
- `POST /api/v1/auth/login` : Login and receive token via Keycloak flow.
- `GET /api/v1/auth/profile` : Protected; returns user profile (requires Bearer token).

Example curl (health):

```bash
curl -s http://localhost:8080/health | jq
```

Example curl (protected endpoint, replace `<TOKEN>`):

```bash
curl -H "Authorization: Bearer <TOKEN>" http://localhost:8080/api/v1/auth/profile
```

**Keycloak integration notes**
- By default the project expects a Keycloak server reachable at `KEYCLOAK_URL` and a client configured for this service (client id `KEYCLOAK_CLIENT`).
- When using the included `docker-compose.yml`, Keycloak is bootstrapped in dev mode and reachable at `http://localhost:8180`.
- Configure a realm, client, and client secret in Keycloak if you need private clients or different flows.

**Development**
- Project layout summary:
  - `cmd/api` : application entrypoint.
  - `internal/config` : environment/config loader.
  - `internal/database` : MongoDB connection helpers.
  - `internal/handlers` : HTTP handlers for auth flows.
  - `internal/middleware` : auth middleware for protected routes.
  - `pkg/keycloak` : Keycloak client wrapper.

**Useful commands**
- Build binary: `go build -o bin/auth-service ./cmd/api`
- Run tests: `go test ./...` (if tests are present)

**Contributing**
- Feel free to open issues or PRs. Keep changes small and include tests where appropriate.

**License**
- Check repository root for a `LICENSE` file or add one if missing.

---

If you'd like, I can also:
- Add a small `Makefile` target examples for running locally.
- Create a `README` section with environment variable examples copied into an `.env.example` file.


### Keycloak client setup (quick steps)

1. Open Keycloak admin console: http://localhost:8180  
2. Login with: `admin` / `admin`  
3. Go to Clients → Create client:
  - Client ID: `auth-service`
  - Access type / Client authentication: enable client authentication (confidential client)
  - Authorization: OFF  
  - Click Next / Save
4. Enable authentication flows:
  - Standard Flow (on)
  - Direct Access Grants (required for password login) (on)
  - Service Accounts Roles (optional — enable if using client credentials)
5. Open the Credentials tab for the client and copy the Client Secret.
6. Update your docker-compose or environment with the copied secret, for example:

```yaml
environment:
  - KEYCLOAK_URL=http://localhost:8180
  - KEYCLOAK_REALM=master
  - KEYCLOAK_CLIENT=auth-service
  - KEYCLOAK_SECRET="your-copied-secret-here"
```

Notes:
- Using a confidential client with client authentication lets the service exchange credentials securely.  
- If you only use browser-based flows, a public client may be appropriate (no secret).
- Restart the stack after changing environment variables so the service picks up the new secret.

File created: `README.md`
