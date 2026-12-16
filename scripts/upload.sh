#!/usr/bin/env bash
set -euo pipefail

# Helper script for uploading files from an AI agent or CLI:
#   ./scripts/upload.sh ./deck.pptx "Q4 Presentation" "presentation,work"

UPLOADER_URL="${UPLOADER_URL:-http://127.0.0.1:8080}"
API_TOKEN="${API_TOKEN:-}"

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <file_path> [note] [tags_comma_separated]" >&2
  exit 1
fi

FILE_PATH="$1"
NOTE="${2:-}"
TAGS="${3:-}"

if [[ ! -f "$FILE_PATH" ]]; then
  echo "Error: file not found: $FILE_PATH" >&2
  exit 1
fi

CURL_ARGS=(
  -sS -f
  -X POST "${UPLOADER_URL%/}/api/files"
  -F "file=@${FILE_PATH}"
)

if [[ -n "$NOTE" ]]; then
  CURL_ARGS+=(-F "note=${NOTE}")
fi

if [[ -n "$TAGS" ]]; then
  CURL_ARGS+=(-F "tags=${TAGS}")
fi

if [[ -n "$API_TOKEN" ]]; then
  CURL_ARGS+=(-H "X-API-Key: ${API_TOKEN}")
fi

curl "${CURL_ARGS[@]}"
echo
