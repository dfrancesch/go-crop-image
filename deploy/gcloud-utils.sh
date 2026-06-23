#!/usr/bin/env bash

invoke_gcloud() {
  gcloud "$@"
  local exit_code=$?
  if [[ $exit_code -ne 0 ]]; then
    exit "$exit_code"
  fi
}

test_gcs_bucket_exists() {
  local bucket_name="$1"
  if gcloud storage buckets describe "gs://${bucket_name}" >/dev/null 2>&1; then
    return 0
  fi
  return 1
}
