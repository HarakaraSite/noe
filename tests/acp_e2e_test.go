//go:build e2e

package e2e_test

import (
	_ "embed"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

//go:embed fixtures/acp/client.mjs
var acpClientFixture string

func TestACPV2StandaloneCLI(t *testing.T) {
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	agent := filepath.Join(t.TempDir(), "acp-test-agent"+suffix)
	build := exec.CommandContext(t.Context(), "go", "build", "-o", agent, filepath.Join(repoRootPath, "tests", "fixtures", "acp", "agent.go"))
	build.Env = envWith(os.Environ(), "CGO_ENABLED", "0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ACP fixture: %v\n%s", err, output)
	}

	binary := filepath.Join(t.TempDir(), "noe"+suffix)
	copyACPTestBinary(t, binary)
	config := filepath.Join(t.TempDir(), "config.json")
	writeFixture(t, config, "{}")

	runPhase := func(t *testing.T, dir, phase, savedID, wantTrace string) string {
		t.Helper()
		result := runCLIExecutable(t, binary, dir, map[string]string{
			"NOE_CONFIG_FILE":   config,
			"NOE_E2E_ACP_AGENT": agent,
			"NOE_E2E_ACP_PHASE": phase,
			"NOE_E2E_ACP_ID":    savedID,
		}, nil, "eval", "--timeout=8s", acpClientFixture)
		trace, traceErr := os.ReadFile(filepath.Join(dir, phase+".trace"))
		wantOutput := phase + " passed\n"
		if phase == "new" {
			wantOutput += "acp-fixture-session\n"
		}
		if result.exitCode != 0 || result.stdout != wantOutput || result.stderr != "" {
			t.Fatalf("ACP %s exit=%d\nstdout:\n%s\nstderr:\n%s\npeer trace (%v):\n%s",
				phase, result.exitCode, result.stdout, result.stderr, traceErr, trace)
		}
		if traceErr != nil {
			t.Fatal(traceErr)
		}
		gotTrace := string(trace)
		if phase == "missing" {
			// A failed spawn may force cleanup before the peer reads stdin EOF.
			gotTrace = strings.TrimSuffix(gotTrace, "stdin EOF\n")
		}
		if gotTrace != wantTrace {
			t.Fatalf("ACP %s trace = %q, want %q", phase, gotTrace, wantTrace)
		}
		return strings.TrimSpace(strings.TrimPrefix(result.stdout, phase+" passed\n"))
	}

	const newSession = "initialize\nsession/new\nsession/prompt\n"
	const closedSession = "session/close\nstdin EOF\n"
	t.Run("durable session", func(t *testing.T) {
		// Each phase starts a fresh NOE process and a fresh peer. Only the peer's
		// data in this workspace carries over from the original turn to resume.
		dir := t.TempDir()
		id := runPhase(t, dir, "new", "", newSession+"response \"permit-save\"\n"+closedSession)
		runPhase(t, dir, "resume", id, "initialize\nsession/resume\nsession/prompt\n"+closedSession)
		runPhase(t, dir, "resume-busy", id, "initialize\nsession/resume\nsession/cancel\nsession/prompt\n"+closedSession)
	})
	t.Run("unknown session", func(t *testing.T) {
		runPhase(t, t.TempDir(), "missing", "", "initialize\nsession/resume\n")
	})
	t.Run("cancel running prompt", func(t *testing.T) {
		runPhase(t, t.TempDir(), "cancel", "", newSession+"session/cancel\n"+closedSession)
	})
	t.Run("foreground error", func(t *testing.T) {
		runPhase(t, t.TempDir(), "failure", "", newSession+closedSession)
	})
	t.Run("agent exits mid-prompt", func(t *testing.T) {
		runPhase(t, t.TempDir(), "eof", "", newSession+"agent exit without idle\n")
	})
}

func copyACPTestBinary(t *testing.T, path string) {
	t.Helper()
	source, err := os.Open(cliPath)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	target, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		t.Fatal(err)
	}
	_, copyErr := io.Copy(target, source)
	closeErr := target.Close()
	if copyErr != nil || closeErr != nil {
		t.Fatalf("copy CLI: %v, close: %v", copyErr, closeErr)
	}
}
