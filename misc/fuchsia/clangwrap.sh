#!/bin/bash
set -eu

if [[ "${GOOS}" != "fuchsia" ]]; then
	exec "${CLANG_PREFIX}/bin/clang"
fi

case "${GOARCH}" in
arm64)
	CLANG_TRIPLE="arm64-fuchsia";;
amd64)
	CLANG_TRIPLE="x86_64-fuchsia";;
*)
	echo >&2 "Unsupported architecture: ${GOARCH}"
	exit 1;;
esac

extra_args=(-v)
# -Qunused-arguments is used to avoid issues with intermediate builds that don't directly link fdio.
extra_args+=(-Qunused-arguments)
extra_args+=(-I"${FDIO_INCLUDE}")
extra_args+=(-L"${FUCHSIA_SHARED_LIBS}")

exec ${CLANG_PREFIX}/clang \
	--target=${CLANG_TRIPLE} \
	--sysroot=${ZIRCON_SYSROOT} \
	"${extra_args[@]}" \
	"$@"