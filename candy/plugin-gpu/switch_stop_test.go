package gpu

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opencharly/spec/spec"
)

// a process whose command line equals cmdline is running.
func commandRunning(t *testing.T, cmdline string) bool {
	t.Helper()
	paths, err := filepath.Glob("/proc/[0-9]*/cmdline")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if strings.TrimRight(strings.ReplaceAll(string(raw), "\x00", " "), " ") == cmdline {
			return true
		}
	}
	return false
}

// A switch script that outlives its bound is reported as a wedge, and its process group goes with
// it: a descendant the script started cannot outlive the bound and keep the GPU busy. Without the
// stop sequence only the direct child is killed and the descendant runs on.
func TestRunGPUSwitchScriptEndsItsGroupAtTheBound(t *testing.T) {
	origCmd, origTimeout := gpuSwitchCommand, gpuSwitchTimeout
	defer func() { gpuSwitchCommand, gpuSwitchTimeout = origCmd, origTimeout }()
	gpuSwitchCommand = []string{"bash", "-c"} // no root needed for the test
	gpuSwitchTimeout = time.Second

	start := time.Now()
	_, err := runGPUSwitchScript("sleep 43 & echo started; sleep 300")
	took := time.Since(start)
	if !errors.Is(err, spec.ErrGPUSwitchWedged) {
		t.Fatalf("err = %v, want spec.ErrGPUSwitchWedged", err)
	}
	if took > 8*time.Second {
		t.Fatalf("runGPUSwitchScript returned after %s; its 1s bound plus the grace was exceeded", took)
	}
	if commandRunning(t, "sleep 43") {
		t.Fatal("a descendant of the switch script outlived the bound")
	}
}
