#!/bin/bash
# This uses the Fuchsia clang and Magenta sysroot.
set -eu

if [ "$FUCHSIA_ROOT" == "" ]; then
	echo "clangwrap.sh: missing FUCHSIA_ROOT env variable" >&2
	exit 1
fi
if [ "$FUCHSIA_OUT_DIR" == "" ]; then
	echo "clangwrap.sh: missing FUCHSIA_OUT_DIR env variable" >&2
	exit 1
fi

if [ "$GOHOSTARCH" == "amd64" ]; then
	HOST_ARCH="x86_64"
elif [ "$GOHOSTARCH" == "arm64" ]; then
	HOST_ARCH="aarch64"
else
	echo "clangwrap.sh: missing/invalid GOHOSTARCH env variable" >&2
	exit 1
fi

if [ "$GOHOSTOS" == "linux" ]; then
	HOST_OS="linux"
elif [ "$GOHOSTOS" == "darwin" ]; then
	HOST_OS="darwin"
else
	echo "clangwrap.sh: missing/invalid GOHOSTOS env variable" >&2
	exit 1
fi

if [ "$GOARCH" == "amd64" ]; then
	TARGET_ARCH="x86_64"
elif [ "$GOHOSTARCH" == "arm64" ]; then
	TARGET_ARCH="aarch64"
else
	echo "clangwrap.sh: missing/invalid GOARCH env variable" >&2
	exit 1
fi

compiler=${FUCHSIA_ROOT}/buildtools/toolchain/clang+llvm-${HOST_ARCH}-${HOST_OS}/bin/clang

if [[ $GOOS != "fuchsia" ]]; then
	exec $compiler "$@"
fi

exec $compiler \
	--target=${TARGET_ARCH}-fuchsia \
	--sysroot=${FUCHSIA_OUT_DIR}/sysroot/${TARGET_ARCH}-fuchsia \
	"$@"
