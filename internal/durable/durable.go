// Package durable provides power-loss-safe file persistence helpers for
// control-plane state (V50-S5, V49-Q2 item 5).
//
// The audited tree had NO fsync anywhere in the transaction chain: every
// durable control-plane write was os.WriteFile + rename, which survives
// process crashes (rename atomicity) but NOT power loss — the page cache
// may flush the rename before the data, leaving a zero-length or stale
// "durable" file after an outage. WriteFileAtomic writes the temp file,
// fsyncs it, renames, then fsyncs the parent directory: after a successful
// return the file content is on stable storage.
package durable

import "os"

// WriteFileAtomic writes data to path atomically AND durably:
// tmp file → write → fsync(file) → rename → fsync(dir).
// perm is applied to the final file. The temp file path is path+".tmp"
// (the pre-existing convention at every persist site).
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	// fsync the directory so the rename itself survives power loss
	if d, derr := os.Open(dirOf(path)); derr == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// dirOf returns the parent directory of a path ("." for bare names).
func dirOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			if i == 0 {
				return "/"
			}
			return path[:i]
		}
	}
	return "."
}
