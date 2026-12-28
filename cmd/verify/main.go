package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Exit codes of the verifier.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

// verificationEnv is fixed for every verification command: module and
// network resolution are disabled.
var verificationEnv = []string{"GOENV=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOVCS=*:off", "GOWORK=off", "CGO_ENABLED=0", "GOFLAGS=-mod=readonly"}

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, runtime.GOROOT(), os.Stdout, os.Stderr))
}

// run executes the bounded verification and returns the process exit code.
func run(args []string, getenv func(string) string, defaultGOROOT string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "all" {
		fmt.Fprintln(stderr, "usage: verify all")
		return exitUsage
	}
	goBin, gofmt := getenv("OBDIA_GO_BIN"), getenv("OBDIA_GOFMT_BIN")
	if goBin == "" {
		goBin = filepath.Join(defaultGOROOT, "bin", "go")
	}
	if gofmt == "" {
		gofmt = filepath.Join(defaultGOROOT, "bin", "gofmt")
	}
	if !filepath.IsAbs(goBin) || !filepath.IsAbs(gofmt) {
		fmt.Fprintln(stderr, "absolute Go tool paths required")
		return exitUsage
	}
	goRoot := filepath.Dir(filepath.Dir(goBin))
	if filepath.Clean(gofmt) != filepath.Join(goRoot, "bin", "gofmt") || filepath.Clean(goBin) != filepath.Join(goRoot, "bin", "go") {
		fmt.Fprintln(stderr, "Go tools must be the go and gofmt pair from one absolute GOROOT")
		return exitUsage
	}
	version, err := exec.Command(goBin, "version").Output() // #nosec G204,G702 -- validated absolute binary under runtime GOROOT.
	if err != nil || !strings.HasPrefix(string(version), "go version go1.26.5 ") {
		fmt.Fprintln(stderr, "exact Go 1.26.5 toolchain required")
		return exitFailed
	}
	// gofmt -d can exit 0 while printing a diff, so any output is a failure.
	// #nosec G204,G702 -- executable path is absolute and paired under one GOROOT; arguments are constants.
	format := exec.Command(gofmt, "-d", "cmd", "internal")
	format.Env = append(os.Environ(), verificationEnv...)
	var diff bytes.Buffer
	format.Stdout, format.Stderr = &diff, stderr
	if err := format.Run(); err != nil || diff.Len() > 0 {
		_, _ = stdout.Write(diff.Bytes())
		fmt.Fprintln(stderr, "verification failed: gofmt")
		return exitFailed
	}
	for _, args := range [][]string{{goBin, "vet", "./..."}, {goBin, "test", "-count=1", "./..."}} {
		// #nosec G204,G702 -- executable paths are absolute, paired under one GOROOT,
		// and arguments are fixed constants rather than caller-controlled values.
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout, cmd.Stderr = stdout, stderr
		cmd.Env = append(os.Environ(), verificationEnv...)
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(stderr, "verification failed:", filepath.Base(args[0]))
			return exitFailed
		}
	}
	return exitOK
}
