#!/usr/bin/env python
# Copyright 2016 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Top-level build script for go.
# Build Go compiler capable of targetting Fuchsia.

import os
import stat
import sys
from subprocess import call
from shutil import copyfile

def main():
  if len(sys.argv) != 3:
    print(sys.argv[0] + ' expected two args: FUCHSIA ROOT and output path')
    sys.exit(-1)

  fuchsia_root = sys.argv[1]
  go_output_path = sys.argv[2]

  old_cwd = os.getcwd()
  go_dir = os.path.dirname(os.path.realpath(__file__))
  os.chdir(go_dir + '/src')
  # XXX This is a hack. Un-hack it?
  os.environ['GOROOT_BOOTSTRAP'] = '/usr/lib/google-golang/'
  os.environ['MAGENTA'] = fuchsia_root + '/magenta'
  os.environ['GOOS'] = 'fuchsia'
  os.environ['CGO_ENABLED'] = '1'
  os.environ['CC_FOR_TARGET'] = go_dir + '/misc/fuchsia/gccwrap.sh'

  # Actually compile Go
  r = call(['./make.bash'], env=os.environ)

  # Copy the output binary into a known location
  copyfile(go_dir + '/bin/go', go_output_path)

  # Ensure the output binary is executable
  st = os.stat(go_output_path)
  os.chmod(go_output_path, st.st_mode | stat.S_IEXEC)

  os.chdir(old_cwd)

  return r

if __name__ == '__main__':
      main()
