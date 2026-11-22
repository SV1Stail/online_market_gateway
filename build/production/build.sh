#!/bin/sh

set -eu

usage() {
    echo "Usage: $0 <version>" >&2
    echo "Example: IMAGE_PREFIX=registry.example.com/team/online-market $0 1.0.0" >&2
    echo "Optional: CONTRACTS_CONTEXT=/path/to/online_market/backend" >&2
}

version=${1:-}
case "${version}" in
    ""|[!A-Za-z0-9]*|*[!A-Za-z0-9._-]*)
        usage
        exit 2
        ;;
esac

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repository_root=$(CDPATH= cd -- "${script_dir}/../.." && pwd)
contracts_context=${CONTRACTS_CONTEXT:-${repository_root}/../online_market/backend}

if ! command -v docker >/dev/null 2>&1; then
    echo "docker is not installed or not available in PATH" >&2
    exit 1
fi

if [ ! -d "${contracts_context}" ]; then
    echo "contracts context is missing: ${contracts_context}" >&2
    exit 1
fi

image_prefix=${IMAGE_PREFIX:-online-market}
target_platform=${TARGET_PLATFORM:-linux/amd64}
gateway_image=${GATEWAY_IMAGE:-${image_prefix}-gateway:${version}}
output_file=${OUTPUT_ENV_FILE:-${script_dir}/.images.env}

revision=$(git -C "${repository_root}" rev-parse --verify HEAD 2>/dev/null || echo unknown)
build_date=$(date -u '+%Y-%m-%dT%H:%M:%SZ')

docker build \
    --platform "${target_platform}" \
    --file "${repository_root}/build/Dockerfile" \
    --build-context "contracts=${contracts_context}" \
    --build-arg "VERSION=${version}" \
    --build-arg "REVISION=${revision}" \
    --build-arg "BUILD_DATE=${build_date}" \
    --tag "${gateway_image}" \
    "${repository_root}"

umask 077
{
    echo "GATEWAY_IMAGE=${gateway_image}"
} > "${output_file}"

if [ "${PUSH:-0}" = "1" ]; then
    docker push "${gateway_image}"
fi

echo "Built ${gateway_image}"
echo "Image manifest: ${output_file}"
