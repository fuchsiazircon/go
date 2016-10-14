#!/bin/sh
# This uses the Fuchsia clang and Magenta sysroot.
set -eu

if [ "$HOST_ARCH" == "" ]; then
	echo "clangwrap.sh: missing HOST_ARCH env variable" >&2
	exit 1
fi

if [ "$HOST_OS" == "" ]; then
	echo "clangwrap.sh: missing HOST_OS env variable" >&2
	exit 1
fi

if [ "$TARGET_ARCH" == "" ]; then
	echo "clangwrap.sh: missing TARGET_ARCH env variable {aarch64,x86_64}" >&2
	exit 1
fi

if [ "$SDK" == "" ]; then
	echo "clangwrap.sh: missing fuchsia SDK env variable" >&2
	exit 1
fi

exec $SDK/toolchain/clang+llvm-${HOST_ARCH}-${HOST_OS}/bin/clang \
	--target=${TARGET_ARCH}-fuchsia \
	--sysroot=$SDK/sysroot/${TARGET_ARCH}-fuchsia \
	"$@"
