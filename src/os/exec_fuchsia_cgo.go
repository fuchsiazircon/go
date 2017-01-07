// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build fuchsia

package os

// #cgo fuchsia LDFLAGS: -llaunchpad
// #include <launchpad/launchpad.h>
// #include <magenta/types.h>
// #include <magenta/syscalls.h>
// #include <magenta/syscalls/object.h>
// #include <stdlib.h>
import "C"
import (
	"errors"
	"syscall"
	"syscall/mx"
	"unsafe"
)

func makeCStringArray(s []string) []*C.char {
	ret := make([]*C.char, len(s)+1)
	for i, s := range s {
		ret[i] = (*C.char)(C.CString(s))
	}
	ret[len(ret)-1] = nil
	return ret
}

func freeCStringArray(a []*C.char) {
	for i := range a {
		if a[i] != nil {
			C.free(unsafe.Pointer(a[i]))
		}
	}
}

const debugSpew = false

func launchpadTransferFileToTargetFd(lp *C.launchpad_t, f *File, target int) error {
	if f == nil {
		return nil
	}
	handles, err := syscall.HandlesForFD(int(f.Fd()))
	if err != nil {
		if debugSpew {
			println("err unwrapping", err)
		}
		return err
	}
	handlesC := make([]C.mx_handle_t, 3) // MXIO_MAX_HANDLES
	typesC := make([]C.uint32_t, 3)      // MXIO_MAX_HANDLES
	// TODO: detecting the type of file from the number of handles is super gross. Clone() should
	// probably give us the type bits that we can mix the target fd with
	switch len(handles) {
	case 1:
		// pipe case
		handlesC[0] = C.mx_handle_t(handles[0])
		// 0x12 == MX_HND_TYPE_MXIO_PIPE
		typesC[0] = C.uint32_t(0x12 | target<<16)
	case 2:
		// rio case
		handlesC[0] = C.mx_handle_t(handles[0])
		handlesC[1] = C.mx_handle_t(handles[1])
		// 0x11 == MX_HND_TYPE_MXIO_REMOTE
		typesC[0] = C.uint32_t(0x11 | target<<16)
		typesC[1] = C.uint32_t(0x11 | target<<16)
	default:
		if debugSpew {
			println("unexpected number of handles in file:", len(handles))
		}
		return errors.New("unwrapping file")
	}
	if debugSpew {
		println("trying to transfer", len(handles), "values", handlesC[0], handlesC[1], "types", typesC[0], typesC[1])
	}
	status := mx.Status(C.launchpad_add_handles(lp, C.size_t(len(handles)), &(handlesC[0]), &(typesC[0])))
	if status != mx.ErrOk {
		if debugSpew {
			println("failed to transfer file:", status)
		}
		return errors.New("transfer file")
	}
	return nil
}

func launchpadLaunchMxio(name string, argv []string, attr *ProcAttr) (mx.Handle, error) {
	// TODO consume handles on error
	nameC := C.CString(name)
	defer C.free(unsafe.Pointer(nameC))
	argvC := makeCStringArray(argv)
	defer freeCStringArray(argvC)
	env := Environ()
	if attr.Env != nil {
		env = attr.Env
	}
	envC := makeCStringArray(env)
	defer freeCStringArray(envC)
	vmo := mx.Handle(C.launchpad_vmo_from_file(argvC[0]))
	jobToChild := mx.Handle(0)
	job := mx.Handle(C.launchpad_get_mxio_job())
	if job > 0 {
		err := error(nil)
		jobToChild, err = job.Duplicate(mx.RightSameRights)
		if err != nil {
			return 0, errors.New("duplicating job")
		}
	}
	lp := &C.launchpad_t{}
	status := mx.Status(C.launchpad_create(C.mx_handle_t(jobToChild), argvC[0], &lp))
	if status != mx.ErrOk {
		vmo.Close()
		return 0, errors.New("launchpad_create")
	}
	defer C.launchpad_destroy(lp)
	status = mx.Status(C.launchpad_elf_load(lp, C.mx_handle_t(vmo)))
	if status != mx.ErrOk {
		return 0, errors.New("loading elf")
	}
	status = mx.Status(C.launchpad_load_vdso(lp, C.mx_handle_t(0)))
	if status != mx.ErrOk {
		return 0, errors.New("loading vdso")
	}
	status = mx.Status(C.launchpad_arguments(lp, C.int(len(argvC)-1), &(argvC[0])))
	if status != mx.ErrOk {
		return 0, errors.New("arguments")
	}
	status = mx.Status(C.launchpad_environ(lp, &(envC[0])))
	if status != mx.ErrOk {
		return 0, errors.New("environ")
	}
	/*
		status = mx.Status(C.launchpad_add_all_mxio(lp))
		if status != mx.ErrOk {
			return 0, errors.New("add_all_mxio")
		}
	*/
	status = mx.Status(C.launchpad_clone_mxio_root(lp))
	if status != mx.ErrOk {
		return 0, errors.New("clone_mxio_root")
	}
	status = mx.Status(C.launchpad_clone_mxio_cwd(lp)) // TODO: Go to Attr.Dir
	if status != mx.ErrOk {
		return 0, errors.New("clone_mxio_cwd")
	}
	if debugSpew {
		println("have", len(attr.Files), "files to clone down")
	}
	// TODO: how should attr.Files[3:] be handled?
	for i, f := range attr.Files {
		if err := launchpadTransferFileToTargetFd(lp, f, i); err != nil {
			return 0, err
		}
	}
	// status = C.launchpad_add_handles(lp, hnds_count, handles, ids)
	h := mx.Handle(C.launchpad_start(lp))
	if h < 0 {
		return 0, errors.New("launchpad error")
	}
	return h, nil
}

// TODO: get/generate these in syscalls/mx
const signalTaskTerminated = mx.Signals(1 << 3)
const objectInfoProcess = 3

func (p *Process) kill() error {
	procHandle := mx.Handle(p.handle)
	status := mx.Sys_task_kill(procHandle)
	if status != mx.ErrOk {
		return errors.New("kill error: " + itoa(int(status)))
	}
	return nil
}

func (p *Process) wait() (ps *ProcessState, err error) {
	procHandle := mx.Handle(p.handle)
	_, err = procHandle.WaitOne(signalTaskTerminated, mx.TimensecInfinite)
	if err != nil {
		return nil, err
	}
	procInfo := C.mx_info_process_t{}
	status := mx.Sys_object_get_info(procHandle, objectInfoProcess, unsafe.Pointer(&procInfo), C.sizeof_mx_info_process_t, nil, nil)
	if status != mx.ErrOk {
		return nil, errors.New("error retreiving process info")
	}
	return &ProcessState{int(procInfo.return_code)}, nil
}
