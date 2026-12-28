#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
module_dir="$(cd "${script_dir}/.." && pwd)"
ffi_dir="$(cd "${script_dir}/../../bytereport_ffi" && pwd)"

goos="$(go env GOOS)"
goarch="$(go env GOARCH)"
platform="${goos}_${goarch}"

echo "building bytereport_ffi for ${platform}"
# Signing is part of the published library (odd/tasks/signature-licence-api.md S13).
cargo build --release --features signing --manifest-path "${ffi_dir}/Cargo.toml"

header_src="${ffi_dir}/include/bytereport_ffi/bytereport_ffi.h"
header_dest="${module_dir}/native/include/bytereport_ffi/bytereport_ffi.h"
if [[ ! -f "${header_src}" ]]; then
	echo "error: expected FFI header is missing: ${header_src}" >&2
	exit 1
fi
mkdir -p "$(dirname "${header_dest}")"
cp "${header_src}" "${header_dest}"

release_dir="${ffi_dir}/target/release"
native_dir="${module_dir}/native/${platform}"
mkdir -p "${native_dir}"

copy_required() {
	local src="$1"
	local name="$2"
	if [[ ! -f "${src}" ]]; then
		echo "error: expected native artifact is missing for ${platform}: ${src}" >&2
		exit 1
	fi
	cp "${src}" "${native_dir}/${name}"
}

case "${platform}" in
windows_amd64)
	copy_required "${release_dir}/bytereport_ffi.dll" "bytereport_ffi.dll"
	copy_required "${release_dir}/bytereport_ffi.dll.lib" "bytereport_ffi.dll.lib"
	;;
linux_amd64 | linux_arm64)
	copy_required "${release_dir}/libbytereport_ffi.so" "libbytereport_ffi.so"
	;;
darwin_amd64 | darwin_arm64)
	copy_required "${release_dir}/libbytereport_ffi.dylib" "libbytereport_ffi.dylib"
	;;
*)
	echo "error: unsupported platform ${platform}; expected windows_amd64, linux_amd64, linux_arm64, darwin_amd64, or darwin_arm64" >&2
	exit 1
	;;
esac

echo "copied native library into ${native_dir}"
