#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="${SCRIPT_DIR}/config.env"

if [[ ! -f "$CONFIG_FILE" ]]; then
  echo "Missing deploy/config.env. Copy deploy/config.env.example and set your values." >&2
  exit 1
fi

# shellcheck source=config.env
source "$CONFIG_FILE"
source "${SCRIPT_DIR}/gcloud-utils.sh"

require_gcloud() {
  if ! command -v gcloud >/dev/null 2>&1; then
    cat >&2 <<'EOF'
gcloud CLI not found.

Install Google Cloud SDK:
  https://cloud.google.com/sdk/docs/install

Then restart your terminal and run:
  gcloud auth login
  gcloud auth application-default login
EOF
    exit 1
  fi
}

require_gcloud

echo "==> Setting active project: ${PROJECT_ID}"
gcloud config set project "${PROJECT_ID}"

echo "==> Enabling required APIs"
gcloud services enable storage.googleapis.com run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com

echo "==> Creating bucket gs://${BUCKET_NAME} (location: ${REGION})"
if test_gcs_bucket_exists "${BUCKET_NAME}"; then
  echo "Bucket already exists, skipping creation."
else
  invoke_gcloud storage buckets create "gs://${BUCKET_NAME}" \
    --location="${REGION}" \
    --uniform-bucket-level-access
fi

echo "==> Granting public read access on bucket objects"
gcloud storage buckets add-iam-policy-binding "gs://${BUCKET_NAME}" \
  --member=allUsers \
  --role=roles/storage.objectViewer

echo "==> Resolving Cloud Run runtime service account"
project_number="$(gcloud projects describe "${PROJECT_ID}" --format="value(projectNumber)")"
run_service_account="${project_number}-compute@developer.gserviceaccount.com"

echo "==> Granting write access to Cloud Run default service account: ${run_service_account}"
gcloud storage buckets add-iam-policy-binding "gs://${BUCKET_NAME}" \
  --member="serviceAccount:${run_service_account}" \
  --role=roles/storage.objectAdmin

echo ""
echo "GCS setup complete."
echo "  Bucket: gs://${BUCKET_NAME}"
echo "  Public URL pattern: https://storage.googleapis.com/${BUCKET_NAME}/<object>"
echo ""
echo "Next step: ./deploy/deploy-cloudrun.sh"
