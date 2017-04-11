#!/usr/bin/env python
# Copyright 2016 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Top-level build script for go.
# Build Go compiler capable of targetting Fuchsia.

import argparse
import fnmatch
import os
import stat
import subprocess
import shutil
import sys


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--fuchsia-root', help='Path to root of Fuchsia project',
                        required=True)
    parser.add_argument('--goroot-final', help='Path to final Go root',
                        required=True)
    parser.add_argument('--go-bootstrap-path', help='Path to bootstrap go',
                        required=True)
    parser.add_argument('--go-host-os', required=True)
    parser.add_argument('--go-host-arch', required=True)
    parser.add_argument('--go-target-arch', required=True)
    parser.add_argument('--depfile', help='Go toolchain depfile to generate',
                        required=True)
    args = parser.parse_args()

    os.environ['GOROOT_BOOTSTRAP'] = args.go_bootstrap_path
    os.environ['GOROOT_FINAL'] = args.goroot_final
    os.environ['CGO_ENABLED'] = '1'

    os.environ['FUCHSIA'] = args.fuchsia_root
    os.environ['MAGENTA'] = os.path.join(args.fuchsia_root, 'magenta')
    os.environ['CC_FOR_TARGET'] = os.path.join(args.goroot_final,
                                               'misc/fuchsia/gccwrap.sh')

    # Host
    os.environ['GOHOSTOS'] = args.go_host_os
    os.environ['GOHOSTARCH'] = args.go_host_arch

    # Target
    os.environ['GOOS'] = 'fuchsia'
    os.environ['GOARCH'] = args.go_target_arch

    # Make a target-specific GOROOT.
    #
    # This ensures that the ninja build for a target does not tourch
    # the source directories, an important invariant for building
    # against multiple architectures.
    gosrc_dir = os.path.dirname(os.path.realpath(__file__))

    shutil.rmtree(args.goroot_final)
    os.mkdir(args.goroot_final)
    os.mkdir(os.path.join(args.goroot_final, "misc"))
    shutil.copytree(os.path.join(gosrc_dir, "misc/fuchsia"),
                    os.path.join(args.goroot_final, "misc/fuchsia"))
    shutil.copytree(os.path.join(gosrc_dir, "src"),
                    os.path.join(args.goroot_final, "src"))

    old_cwd = os.getcwd()
    os.chdir(gosrc_dir)
    ver = subprocess.check_output("git log -n 1 '--format=format:fuchsia:%h %cd' HEAD", shell=True)

    dep_files = []
    for root, dirnames, filenames in os.walk("src"):
        for filename in filenames:
            if fnmatch.fnmatch(filename, "*_test.go"):
                continue
            dep_files.append(os.path.join(gosrc_dir, root, filename))

    dep_file = open(args.depfile, mode="w")
    dep_file.write("gen/goroot/bin/go:")
    for filename in dep_files:
        dep_file.write(" ")
        dep_file.write(filename)
    dep_file.close()

    os.chdir(os.path.join(args.goroot_final, 'src'))
    ver_file = open("../VERSION", mode="w")
    ver_file.write(ver)
    ver_file.close()

    # Actually compile Go
    try:
        subprocess.check_output(['./make.bash'], env=os.environ, stderr=subprocess.STDOUT)
    except subprocess.CalledProcessError as e:
        print e.output
        print "FAILED: Go compiler toolchain build"
        return 1

    os.chdir(old_cwd)
    return 0


if __name__ == '__main__':
    sys.exit(main())
