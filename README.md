# Image Crop API

Backend service in Go that downloads an image from a public URL, crops it, uploads the result to Google Cloud Storage, and returns the public URL.

## API

### `POST /crop`

Request body:

```json
{
  "imageUrl": "https://domain.com/image.jpg",
  "x": 100,
  "y": 50,
  "width": 200,
  "height": 200
}
```

Response:

```json
{
  "croppedImageUrl": "https://storage.googleapis.com/your-bucket/crop-abc123.jpg"
}
```

### `GET /health`

Health check endpoint for Cloud Run.

## Project structure

```
cmd/api/              HTTP server entrypoint
internal/api/         HTTP handlers and routing
internal/config/      Environment configuration
internal/crop/        Use case orchestration (download → crop → upload)
internal/image/       Reusable image download and crop logic
internal/storage/     Storage abstraction and GCS implementation
```

Core logic is split into small packages with interfaces (`image.Downloader`, `image.Cropper`, `storage.Storage`, `crop.CropService`) so the same components can be reused by future endpoints without duplicating HTTP or infrastructure code.

## Requirements

- Go 1.25+
- A GCP project with a GCS bucket configured for public read access
- Application Default Credentials locally, or a Cloud Run/Cloud Functions service account in production

## Local development

1. Copy `.env.example` and set your bucket name.
2. Authenticate with GCP:

```bash
gcloud auth application-default login
```

3. Run the API:

```bash
set GCS_BUCKET=your-bucket-name
go run ./cmd/api
```

4. Send a request:

```bash
curl -X POST http://localhost:8080/crop ^
  -H "Content-Type: application/json" ^
  -d "{\"imageUrl\":\"https://example.com/image.jpg\",\"x\":0,\"y\":0,\"width\":100,\"height\":100}"
```

## Tests

```bash
go test ./...
```

## Deploy to Cloud Run

Step-by-step deployment lives in `deploy/` (Bash scripts for Git Bash). You need the [Google Cloud SDK](https://cloud.google.com/sdk/docs/install) installed.

### Step 0 — Install and authenticate gcloud

```bash
gcloud auth login
gcloud auth application-default login
```

### Step 1 — Configure deployment variables

```bash
cp deploy/config.env.example deploy/config.env
# Edit deploy/config.env: PROJECT_ID, REGION, SERVICE_NAME, BUCKET_NAME
```

`BUCKET_NAME` must be globally unique (e.g. `f2m-image-crop-yourname-2026`).

### Step 2 — Create and configure the GCS bucket

This script:

- enables Storage, Cloud Run, Cloud Build, and Artifact Registry APIs
- creates the bucket with uniform bucket-level access
- grants public read (`allUsers` → `storage.objectViewer`) so cropped images are accessible
- grants the Cloud Run default service account write access (`storage.objectAdmin`)

```bash
./deploy/setup-gcs.sh
```

### Step 3 — Deploy to Cloud Run

Builds the container from the `Dockerfile`, deploys the service, and sets `GCS_BUCKET`.

```bash
./deploy/deploy-cloudrun.sh
```

### Step 4 — Verify

```bash
# Health check
curl https://YOUR-SERVICE-URL/health

# Crop test
curl -X POST https://YOUR-SERVICE-URL/crop \
  -H "Content-Type: application/json" \
  -d '{"imageUrl":"https://picsum.photos/400/300","x":50,"y":50,"width":150,"height":150}'
```

Expected response:

```json
{
  "croppedImageUrl": "https://storage.googleapis.com/your-bucket/crop-....jpg"
}
```

Open `croppedImageUrl` in a browser to confirm public access.

### Manual commands (reference)

```bash
gcloud run deploy image-crop-api \
  --source . \
  --region europe-west1 \
  --allow-unauthenticated \
  --set-env-vars GCS_BUCKET=your-bucket-name
```

Public access is configured at bucket level via IAM. The Cloud Run service account needs `roles/storage.objectAdmin` on the bucket.

