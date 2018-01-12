#!/bin/bash
# This uses the zircon prebuild C++ toolchain

if [ -z "${ZIRCON}" ]; then
	echo "gccwrap.sh: missing ZIRCON env variable" >&2
	exit 1
fi

zirconsdk="${ZIRCON_SDK}"
if [ -z "${zirconsdk}" ]; then
	echo "gccwrap.sh: missing ZIRCON_SDK env variable" >&2
	exit 1
fi

if [ "$GOARCH" == "amd64" ]; then
	gccbin="$ZIRCON/prebuilt/downloads/x86_64-elf-6.3.0-$(uname)-x86_64/bin/x86_64-elf-gcc"
elif [ "$GOARCH" == "arm64" ]; then
	gccbin="$ZIRCON/prebuilt/downloads/aarch64-elf-6.3.0-$(uname)-x86_64/bin/aarch64-elf-gcc"
else
	echo "gccwrap.sh: unsupported GOARCH: $GOARCH" >&2
	exit 1
fi

compiler=false
extra_args=""

for var in "$@"
do
	if [[ "$var" == "-r" || "$var" == "-c" ]]; then
		compiler=true
	fi
done

zirconpkg="$zirconsdk/pkg"

if ! $compiler; then
	extra_args="-lc $zirconpkg/sysroot/lib/Scrt1.o $zirconpkg/sysroot/lib/libzircon.so"
fi

includepaths=
searchpaths=
packages=(sysroot fdio fs-management launchpad)
for package in "${packages[@]}"
do
	includepaths="$includepaths -I$zirconpkg/$package/include"
	searchpaths="$searchpaths -L$zirconpkg/$package/lib"
done

exec $gccbin \
	--sysroot=$zirconpkg/sysroot \
	$includepaths \
	$searchpaths \
	-nostdlib \
	-fuse-ld=gold \
	-fno-use-linker-plugin \
	-Wl,-nostdlib \
	-Wl,--build-id \
	-Wl,-z,max-page-size=4096 \
	-Wl,-z,combreloc \
	-Wl,-z,relro \
	-Wl,-z,now \
	-Wl,-z,text \
	-Wl,--hash-style=gnu \
	-Wl,--eh-frame-hdr \
	-Wl,-dynamic-linker=ld.so.1 \
	$extra_args \
	"$@"
