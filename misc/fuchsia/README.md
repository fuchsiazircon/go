Go on Fuchsia
=========

The Fuchsia Go compiler uses a two-step build, where the "bootstrap" Go in
`buildtools` is used to build the actual Go compiler used in Fuchsia.

To build a toolchain on Linux for Fuchsia, use the standard build commands
via the `fx` tool:

  TODO replace this url:
  ```
  scripts/fx set [x86-64 || aarch64]
  scripts/fx full-build
  ```
  The resulting Go compiler will be placed in `${FUCHSIA_BUILD_DIR}/goroot`.
  
  However, there are some extra environment variables that need to be set to
  use the compiler effectively, which are automatically set by `fx set`. So,
  use the `fx go build` command to build with the Go compiler.

* For instance, to build a program, junk.go in go/src, use:
  ```
  scripts/fx go build go/src/junk.go
  ```
  This program can be put in a bootfs and run on qemu with:
  ```
  echo bin/junk=junk > junk.manifest
  fuchsia/buildtools/mkbootfs -o junk.bootfs junk.manifest
  ./scripts/run-zircon-x86-64 -x path/to/fuchsia/third_party/go/src/junk.bootfs
  ```
