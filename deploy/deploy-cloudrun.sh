#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
CONFIG_FILE="${SCRIPT_DIR}/config.env"

if [[ ! -f "$CONFIG_FILE" ]]; then
  echo "Missing deploy/config.env. Copy deploy/config.env.example and set your values." >&2
  exit 1
fi

# shellcheck source=config.env
source "$CONFIG_FILE"

require_gcloud() {
  if ! command -v gcloud >/dev/null 2>&1; then
    echo "gcloud CLI not found. Run deploy/setup-gcs.sh prerequisites first." >&2
    exit 1
  fi
}

require_gcloud

echo "==> Setting active project: ${PROJECT_ID}"
gcloud config set project "${PROJECT_ID}"

echo "==> Deploying ${SERVICE_NAME} to Cloud Run (${REGION})"
(
  cd "${REPO_ROOT}"
  gcloud run deploy "${SERVICE_NAME}" \
    --source . \
    --region "${REGION}" \
    --platform managed \
    --allow-unauthenticated \
    --set-env-vars "GCS_BUCKET=${BUCKET_NAME}" \
    --memory 512Mi \
    --timeout 60 \
    --max-instances 3
)

service_url="$(gcloud run services describe "${SERVICE_NAME}" \
  --region "${REGION}" \
  --format="value(status.url)")"

echo ""
echo "Cloud Run deployment complete."
echo "  Service URL: ${service_url}"
echo "  Health:      ${service_url}/health"
echo ""
echo "Test crop endpoint:"
cat <<EOF
curl -X POST "${service_url}/crop" \\
  -H "Content-Type: application/json" \\
  -d '{"imageUrl":"https://picsum.photos/400/300","x":50,"y":50,"width":150,"height":150}'
EOF
