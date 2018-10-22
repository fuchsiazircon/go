// The abigen package provides functionality for parsing Fuchsia's syscalls.abigen file,
// which contains information on syscalls exposed through the vDSO. This file is used to
// generate stubs and implementation in the syscall package.
//
// Example usage:
//
//     p := abigen.NewParser(buffer, "/path/to/syscalls.abigen")
//     syscalls, err := p.Parse()
package abigen
