// +build fuchsia

package dispatch

// Busy-waits until d.mu.serveLoops >= n.
//
// Should only be used by tests.
func (d *Dispatcher) WaitForNServeLoops(n int) {
	for {
		d.mu.RLock()
		loops := d.mu.serveLoops
		d.mu.RUnlock()
		if loops >= n {
			return
		}
	}
}

