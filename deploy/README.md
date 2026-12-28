### Environment

Deployment is driven by `Jenkinsfile` and `deploy/Taskfile.yaml`. The root `Taskfile.yml` loads `.env` via `dotenv`; on Jenkins, provide these as **Secret text job parameters** (or environment variables) so no secrets are committed. Process environment values take precedence over `.env`.

**Required**

Set these as Jenkins **Secret text** parameters. Examples are placeholders — generate your own values and never commit real secrets.

| Variable | Example | Used by | Description |
| --- | --- | --- | --- |
| `POSTGRES_PASSWORD` | `coffee` (dev) / `aB3$xK9!qL2#mN7p` | `deploy/compose.yaml`, `deploy:migrate`, `deploy:seed` | Password for `POSTGRES_USER` (default `coffee`); builds both the in-container DSN and the `docker:5432` DSN. |
| `JWT_SECRET` | `9f8e7d6c5b4a3210fedcba9876543210` | `deploy/compose.yaml` (backend, frontend) | Signing key for access JWTs; no fallback in the API or chat endpoint. |
| `JWT_ISSUER` / `JWT_AUDIENCE` | `coffee` / `coffee-api` | `deploy/compose.yaml` (backend, frontend) | JWT issuer and audience claims; required by the API and chat endpoint. |
| `ID_SECRET` | `development-id-secret-do-not-use-in-production` (dev) / `c7d1e4a8f2b60395...` | `deploy/compose.yaml` (backend) | HMAC key for opaque public IDs; no fallback in the API. |
| `AWS_ACCESS_KEY_ID` | `admin` (dev, matches [`config/s3.json`](../config/s3.json)) | `deploy/compose.yaml`, `deploy:seed` | S3 credentials for SeaweedFS; must match `config/s3.json`. |
| `AWS_SECRET_ACCESS_KEY` | `secret` (dev, matches `config/s3.json`) | `deploy/compose.yaml`, `deploy:seed` | Same as above. |
| `PROVIDER_NAME` | `openai-compatible` | `deploy/compose.yaml` (frontend) | Name of the OpenAI-compatible provider used by the admin chat endpoint (`POST /api/chat`). |
| `PROVIDER_API_KEY` | `sk-...` | `deploy/compose.yaml` (frontend) | API key for the OpenAI-compatible provider; never exposed to the browser. |
| `PROVIDER_URL` | `https://api.example.com/v1` | `deploy/compose.yaml` (frontend) | Base URL of the OpenAI-compatible API (without `/chat/completions`). |
| `MODEL_NAME` | `model-id` | `deploy/compose.yaml` (frontend) | Model identifier sent to the OpenAI-compatible API. |

**Optional**

| Variable | Default | Description |
| --- | --- | --- |
| `POSTGRES_USER` / `POSTGRES_DB` | `coffee` / `coffee` | PostgreSQL user and database name. |
| `S3_BUCKET` | `my-bucket` | SeaweedFS bucket for product images. |
| `AWS_REGION` | `us-east-1` | S3 region. |
| `S3_ENDPOINT` | `http://docker:8333` (`deploy:seed`) | The backend always uses `http://seaweedfs:8333` inside the deploy network; override only if the seeder needs a different endpoint. |
| `SERVER_NAME` | `:80` | Domain for Caddy automatic HTTPS on `:443`. |
| `NG_ALLOWED_HOSTS` | `localhost,127.0.0.1,${SERVER_NAME:-localhost}` | Comma-separated hostnames allowed by Angular 22 SSR's SSRF check; follows `SERVER_NAME` automatically. |
| `GIN_MODE` | `release` | `release` sets `Secure` on the refresh cookie (requires HTTPS); use `debug` for plain HTTP testing. |
| `BACKEND_URL` | `http://backend:8030` (inside Compose) | Backend base URL the frontend uses for the admin chat menu tool (`POST /api/chat`); uses the internal Compose network and requires no manual setting. |
| `SEED_DEMO` | unset (`false`) | Set to `true` to make Jenkins run `task deploy:seed` (demo users with password `password123`, catalog, product images, report orders). |

**Notes**

- `deploy:migrate` and `deploy:seed` run inside the Jenkins container and reach Postgres/SeaweedFS at `docker:5432` and `docker:8333` over the internal Compose bridge; those ports are not published to the host.
- [`config/s3.json`](../config/s3.json) carries dev-only SeaweedFS credentials (`admin`/`secret`); replace both that file and the `AWS_*` values for a real deployment.
- Use `SERVER_NAME` (HTTPS) with `GIN_MODE=release` in production; plain HTTP deployments need `GIN_MODE=debug` or the `Secure` refresh cookie will not be sent by browsers.
