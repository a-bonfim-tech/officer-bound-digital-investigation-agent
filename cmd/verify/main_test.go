package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeToolchain creates <dir>/goroot/bin/{go,gofmt} shell scripts. Every call
// appends its arguments and selected environment variables to FAKE_LOG.
// FAKE_GO_VERSION, FAKE_VET_EXIT, FAKE_TEST_EXIT, FAKE_GOFMT_OUT and
// FAKE_GOFMT_EXIT control the fake behaviour.
func fakeToolchain(t *testing.T) (goBin, gofmtBin, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake toolchain uses POSIX shell scripts")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "goroot", "bin")
	if err := os.MkdirAll(bin, 0o750); err != nil {
		t.Fatal(err)
	}
	logPath = filepath.Join(dir, "calls.log")
	t.Setenv("FAKE_LOG", logPath)
	t.Setenv("FAKE_GO_VERSION", "go1.26.5")
	t.Setenv("FAKE_VET_EXIT", "0")
	t.Setenv("FAKE_TEST_EXIT", "0")
	t.Setenv("FAKE_GOFMT_OUT", "")
	t.Setenv("FAKE_GOFMT_EXIT", "0")
	goScript := `#!/bin/sh
echo "go $* | GOTOOLCHAIN=$GOTOOLCHAIN GOPROXY=$GOPROXY GOFLAGS=$GOFLAGS CGO_ENABLED=$CGO_ENABLED" >> "$FAKE_LOG"
case "$1" in
  version) echo "go version $FAKE_GO_VERSION linux/amd64" ;;
  vet) exit "$FAKE_VET_EXIT" ;;
  test) exit "$FAKE_TEST_EXIT" ;;
esac
`
	gofmtScript := `#!/bin/sh
echo "gofmt $* | GOTOOLCHAIN=$GOTOOLCHAIN" >> "$FAKE_LOG"
printf '%s' "$FAKE_GOFMT_OUT"
exit "$FAKE_GOFMT_EXIT"
`
	goBin, gofmtBin = filepath.Join(bin, "go"), filepath.Join(bin, "gofmt")
	// #nosec G306 -- test-only fake toolchain scripts must be executable; directory is a per-test temp dir.
	if err := os.WriteFile(goBin, []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	// #nosec G306 -- test-only fake toolchain scripts must be executable; directory is a per-test temp dir.
	if err := os.WriteFile(gofmtBin, []byte(gofmtScript), 0o700); err != nil {
		t.Fatal(err)
	}
	return goBin, gofmtBin, logPath
}

func envWith(goBin, gofmtBin string) func(string) string {
	return func(key string) string {
		switch key {
		case "OBDIA_GO_BIN":
			return goBin
		case "OBDIA_GOFMT_BIN":
			return gofmtBin
		}
		return ""
	}
}

type result struct {
	code           int
	stdout, stderr string
}

func runVerify(args []string, getenv func(string) string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, getenv, "/nonexistent-goroot", &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

func calls(t *testing.T, logPath string) []string {
	t.Helper()
	raw, err := os.ReadFile(logPath) // #nosec G304 -- path is a per-test temp file created by fakeToolchain.
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func TestValidVerificationRunsStepsInOrderWithLockedEnvironment(t *testing.T) {
	goBin, gofmtBin, log := fakeToolchain(t)
	got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if got.code != exitOK || got.stderr != "" {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
	want := []string{
		"go version | GOTOOLCHAIN=",
		"gofmt -d cmd internal | GOTOOLCHAIN=local",
		"go vet ./... | GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly CGO_ENABLED=0",
		"go test -count=1 ./... | GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly CGO_ENABLED=0",
	}
	have := calls(t, log)
	if len(have) != len(want) {
		t.Fatalf("calls=%q", have)
	}
	for i := range want {
		if !strings.HasPrefix(have[i], want[i]) {
			t.Fatalf("call %d = %q, want prefix %q", i, have[i], want[i])
		}
	}
}

func TestMalformedArgumentsAreUsageErrors(t *testing.T) {
	goBin, gofmtBin, log := fakeToolchain(t)
	for _, args := range [][]string{nil, {}, {"ALL"}, {"--all"}, {"all", "extra"}, {""}} {
		got := runVerify(args, envWith(goBin, gofmtBin))
		if got.code != exitUsage || got.stderr != "usage: verify all\n" {
			t.Fatalf("args=%q code=%d stderr=%q", args, got.code, got.stderr)
		}
	}
	if c := calls(t, log); c != nil {
		t.Fatalf("tools ran on usage error: %q", c)
	}
}

func TestRelativeToolPathsRejected(t *testing.T) {
	got := runVerify([]string{"all"}, envWith("go", "gofmt"))
	if got.code != exitUsage || got.stderr != "absolute Go tool paths required\n" {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
}

func TestToolsFromDifferentGOROOTsRejected(t *testing.T) {
	goA, _, _ := fakeToolchain(t)
	_, gofmtB, log := fakeToolchain(t)
	got := runVerify([]string{"all"}, envWith(goA, gofmtB))
	if got.code != exitUsage || !strings.Contains(got.stderr, "one absolute GOROOT") {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
	if c := calls(t, log); c != nil {
		t.Fatalf("tools ran: %q", c)
	}
}

func TestMissingToolchainReported(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent-goroot", "bin")
	got := runVerify([]string{"all"}, envWith(filepath.Join(root, "go"), filepath.Join(root, "gofmt")))
	if got.code != exitFailed || got.stderr != "exact Go 1.26.5 toolchain required\n" {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
}

func TestDefaultGOROOTUsedWhenEnvironmentEmpty(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"all"}, func(string) string { return "" }, filepath.Join(t.TempDir(), "goroot"), &stdout, &stderr)
	if code != exitFailed || stderr.String() != "exact Go 1.26.5 toolchain required\n" {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}

func TestWrongToolchainVersionRejected(t *testing.T) {
	for _, version := range []string{"go1.26.4", "go1.26.50", "go1.27.0", "devel"} {
		t.Run(version, func(t *testing.T) {
			goBin, gofmtBin, log := fakeToolchain(t)
			t.Setenv("FAKE_GO_VERSION", version)
			got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
			if got.code != exitFailed || got.stderr != "exact Go 1.26.5 toolchain required\n" {
				t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
			}
			if c := calls(t, log); len(c) != 1 {
				t.Fatalf("steps ran after version rejection: %q", c)
			}
		})
	}
}

func TestUnformattedCodeFailsEvenWhenGofmtExitsZero(t *testing.T) {
	goBin, gofmtBin, log := fakeToolchain(t)
	t.Setenv("FAKE_GOFMT_OUT", "diff internal/x.go\n-a\n+b\n")
	got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if got.code != exitFailed || got.stderr != "verification failed: gofmt\n" || !strings.Contains(got.stdout, "diff internal/x.go") {
		t.Fatalf("code=%d stdout=%q stderr=%q", got.code, got.stdout, got.stderr)
	}
	if c := calls(t, log); len(c) != 2 {
		t.Fatalf("vet or test ran after formatting failure: %q", c)
	}
}

func TestGofmtErrorFails(t *testing.T) {
	goBin, gofmtBin, _ := fakeToolchain(t)
	t.Setenv("FAKE_GOFMT_EXIT", "2")
	got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if got.code != exitFailed || got.stderr != "verification failed: gofmt\n" {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
}

func TestVetFailureStopsBeforeTests(t *testing.T) {
	goBin, gofmtBin, log := fakeToolchain(t)
	t.Setenv("FAKE_VET_EXIT", "1")
	got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if got.code != exitFailed || got.stderr != "verification failed: go\n" {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
	if c := calls(t, log); len(c) != 3 {
		t.Fatalf("go test ran after vet failure: %q", c)
	}
}

func TestTestFailureReported(t *testing.T) {
	goBin, gofmtBin, _ := fakeToolchain(t)
	t.Setenv("FAKE_TEST_EXIT", "1")
	got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if got.code != exitFailed || got.stderr != "verification failed: go\n" {
		t.Fatalf("code=%d stderr=%q", got.code, got.stderr)
	}
}

func TestOutputIsDeterministic(t *testing.T) {
	goBin, gofmtBin, _ := fakeToolchain(t)
	t.Setenv("FAKE_GOFMT_OUT", "diff internal/x.go\n")
	first := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	second := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if first != second {
		t.Fatalf("non-deterministic output:\n%+v\n%+v", first, second)
	}
}

// TestRealGofmtUnformattedFileFails runs the gofmt of the toolchain executing
// the tests (Go 1.26.5 in CI) against an unformatted file.
func TestRealGofmtUnformattedFileFails(t *testing.T) {
	goBin, _, _ := fakeToolchain(t)
	realGofmt := filepath.Join(runtime.GOROOT(), "bin", "gofmt")
	if _, err := os.Stat(realGofmt); err != nil {
		t.Skipf("real gofmt unavailable: %v", err)
	}
	gofmtBin := filepath.Join(filepath.Dir(goBin), "gofmt")
	if err := os.Remove(gofmtBin); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realGofmt, gofmtBin); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	for _, sub := range []string{"cmd", "internal"} {
		if err := os.MkdirAll(filepath.Join(work, sub), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(work, "internal", "x.go"), []byte("package x\nfunc  F( ) {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	got := runVerify([]string{"all"}, envWith(goBin, gofmtBin))
	if got.code != exitFailed || got.stderr != "verification failed: gofmt\n" {
		t.Fatalf("unformatted file passed verification: code=%d stdout=%q stderr=%q", got.code, got.stdout, got.stderr)
	}
}
