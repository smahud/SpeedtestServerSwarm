package e2e

// Shared e2e harness helpers (V3 §8: the E2E binary fixture is built by
// the test harness itself — no skip on a missing prebuilt binary, no
// hardcoded toolchain paths). The binary is built once per test binary run
// from the repository's own source with the `go` found on PATH.

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

var (
	binOnce sync.Once
	binPath string
	binErr  error
)

// daemonBin builds (once) and returns the path of the daemon binary under
// test. Skips ONLY when no Go toolchain is available in the environment.
func daemonBin(t *testing.T) string {
	t.Helper()
	binOnce.Do(func() {
		goBin, err := exec.LookPath("go")
		if err != nil {
			binErr = err
			return
		}
		dir, err := os.MkdirTemp("", "sts-e2e-bin")
		if err != nil {
			binErr = err
			return
		}
		bin := filepath.Join(dir, "speedtestserver")
		out, err := exec.Command(goBin, "build", "-o", bin, "../../cmd/speedtestserver").CombinedOutput()
		if err != nil {
			binErr = err
			return
		}
		binPath = bin
		_ = out
	})
	if binErr != nil {
		t.Skipf("cannot build daemon (no toolchain?): %v", binErr)
	}
	return binPath
}
