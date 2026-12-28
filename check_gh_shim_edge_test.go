package main_test

// Edge tests for S7's one command, shim/check-gh-shim (spec R-28, plan T8,
// test plan TP-C0 to TP-C5, plus TP-C6 the token-leak control). TP-C7, TP-C8 and
// the stored-file check in TP-C5 are from docs/plans/
// 2026-12-28-lead-session-gh-token-reuse-test-plan.md. Task #4741 in the
// maintainer's tracker.
//
// INVOCATION FORM (plan D16, pinned by T7 and recorded when T7 finished):
//
//	check-gh-shim <owner/repo> <clone-path>
//
// Both arguments are positional and required, and the command runs with its
// working directory inside <clone-path>. It exits 0 for pass, 1 for fail and 2
// for inconclusive. A non-zero exit prints one stderr line
//
//	check-gh-shim: <check>: <reason>
//
// where <check> is one of preconditions, byte-compare, pin-canary or
// login-check. Every test below calls it in that form.
//
// Black-box. The tests spawn the tracked command in place as a process and
// assert on its exit code, stdout and stderr. They derive from the spec (R-28),
// the test plan and plan D15/D16/D19, never from the command's source. Declared
// reads: shim_harness_test.go, for process plumbing only (temp roots, the fake
// harness process, PATH wrapping, shimScanTree, git fixture clones); nothing of
// shim/check-gh-shim or shim/gh was read to write an assertion; for the report's
// seeded checks of TP-C5, TP-C7 and TP-C8, shim/check-gh-shim was read to choose
// a scratch edit. The fakes (gh, helper, the deployed
// copy of the shim) and every assertion here are this file's own.
//
// The deployed copy is a byte copy of HEAD's shim/gh placed first on PATH as
// `gh`, so the command's `command -v gh` resolves to it and its pin canary runs
// the real shim against this file's fake helper and fake real-gh. Fixture
// tokens are built at runtime and are not ghs_-shaped.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const edgeCommandRel = "shim/check-gh-shim"

const (
	edgeExpectedRepo = "fixowner/fixrepo"
	edgeOtherRepo    = "otherowner/otherrepo"
)

type edgeFixture struct {
	*shimFixture
	given      string // a clone of a different repository; the command's working directory
	deployed   string // the deployed shim: first `gh` on PATH
	command    string
	ghCanary   string // what the fake real gh prints for `api installation/repositories ...`
	ghLogin    string // what the fake real gh prints for `api user ...`
	ghCallFile string
	helperFile string
}

type edgeResult struct {
	exit   int
	stdout string
	stderr string
}

func edgeCommandPath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(edgeCommandRel)
	if err != nil {
		t.Fatalf("resolve %s: %v", edgeCommandRel, err)
	}
	return p
}

// edgeRequireArtifact fails, never skips, when the command is missing or not
// executable, and names the path.
func edgeRequireArtifact(t *testing.T, path string) {
	t.Helper()
	if msg := edgeArtifactProblem(path); msg != "" {
		t.Fatal(msg)
	}
}

func edgeArtifactProblem(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("S7's command is missing: %s: %v", path, err)
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
		return fmt.Sprintf("S7's command is not an executable file: %s (mode %v)", path, fi.Mode())
	}
	return ""
}

func newEdgeFixture(t *testing.T) *edgeFixture {
	t.Helper()
	e := &edgeFixture{shimFixture: newShimFixture(t)}
	e.command = edgeCommandPath(t)
	edgeRequireArtifact(t, e.command)

	// More tools a check script may reasonably reach for.
	for _, name := range []string{"cmp", "diff", "dirname", "basename", "tail", "cut", "od", "cksum", "realpath", "pwd", "expr", "env", "mktemp", "id", "sleep"} {
		e.wrapTool(name, false)
	}

	// The given clone: a clone of a different repository.
	given := e.newClone("edge-given", "https://github.com/"+edgeOtherRepo)
	resolved, err := filepath.EvalSymlinks(given)
	if err != nil {
		t.Fatalf("resolve %s: %v", given, err)
	}
	e.given = resolved

	// The deployed shim: a byte copy of the tracked one, first on PATH as gh.
	// HEAD's bytes, not the working file: the command compares with HEAD's blob.
	e.deployed = filepath.Join(e.fx, "edge-deployed")
	e.writeDeployed([]byte(shimCommittedText(t)))
	e.setEnv("PATH", e.deployed+":"+e.bin)

	e.ghCallFile = filepath.Join(e.fx, "edge-gh.calls")
	e.helperFile = filepath.Join(e.fx, "edge-helper.calls")
	e.ghCanary = edgeExpectedRepo
	e.ghLogin = "Bot"
	e.install()
	return e
}

func (e *edgeFixture) writeDeployed(content []byte) {
	e.t.Helper()
	if err := os.MkdirAll(e.deployed, 0o755); err != nil {
		e.t.Fatalf("mkdir %s: %v", e.deployed, err)
	}
	if err := os.WriteFile(filepath.Join(e.deployed, "gh"), content, 0o755); err != nil {
		e.t.Fatalf("write deployed shim: %v", err)
	}
}

// install (re)writes the edge fake real-gh and the edge fake helper.
func (e *edgeFixture) install() {
	e.t.Helper()
	shimWriteExec(e.t, filepath.Join(e.fx, "gh-real"),
		"echo \"$*\" >> '"+e.ghCallFile+"'\n"+
			"case \"$1 $2\" in\n"+
			"  'api installation/repositories') printf '%s\\n' '"+e.ghCanary+"' ;;\n"+
			"  'api user') printf '%s\\n' '"+e.ghLogin+"' ;;\n"+
			"  *) echo edge-unexpected-call >&2; exit 9 ;;\n"+
			"esac\n")
	shimWriteExec(e.t, filepath.Join(e.bin, "sigil-helper"),
		"echo \"$*\" >> '"+e.helperFile+"'\nprintf '%s\\n' '"+e.token+"'\n")
}

func (e *edgeFixture) ghCalls() int     { return len(shimReadLines(e.ghCallFile)) }
func (e *edgeFixture) helperCount() int { return len(shimReadLines(e.helperFile)) }

// runCommand runs the command in the pinned form from inside the given clone.
func (e *edgeFixture) runCommand(command, expected, clone string) edgeResult {
	e.t.Helper()
	before := time.Now().UTC().Format("2006-01-02")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, expected, clone)
	cmd.Dir = e.given
	cmd.Env = e.environ()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	res := edgeResult{stdout: out.String(), stderr: errb.String()}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.exit = ee.ExitCode()
	} else if err != nil {
		e.t.Fatalf("run %s: %v", command, err)
	}
	if after := time.Now().UTC().Format("2006-01-02"); after != before {
		e.t.Skipf("inconclusive, not failed: the UTC date rolled from %s to %s during the call; re-run", before, after)
	}
	return res
}

func (e *edgeFixture) run() edgeResult {
	e.t.Helper()
	return e.runCommand(e.command, edgeExpectedRepo, e.given)
}

func (e *edgeFixture) expectNoToken(res edgeResult) {
	e.t.Helper()
	if strings.Contains(res.stdout, e.token) {
		e.t.Errorf("stdout holds the fixture token: %q", res.stdout)
	}
	if strings.Contains(res.stderr, e.token) {
		e.t.Errorf("stderr holds the fixture token: %q", res.stderr)
	}
}

// expectFailure asserts exit code and that stderr carries exactly one
// `check-gh-shim: <check>: ` line, and no such line naming another check.
func (e *edgeFixture) expectFailure(res edgeResult, exit int, check string) {
	e.t.Helper()
	if res.exit != exit {
		e.t.Errorf("exit = %d, want %d; stdout=%q stderr=%q", res.exit, exit, res.stdout, res.stderr)
	}
	prefix := "check-gh-shim: " + check + ": "
	n := 0
	for _, l := range strings.Split(res.stderr, "\n") {
		if strings.HasPrefix(l, "check-gh-shim: ") {
			if strings.HasPrefix(l, prefix) {
				n++
			} else {
				e.t.Errorf("a check-gh-shim line names a check other than %q: %q", check, l)
			}
		}
	}
	if n != 1 {
		e.t.Errorf("expected exactly one stderr line beginning %q, got %d; stderr=%q", prefix, n, res.stderr)
	}
	e.expectNoToken(res)
}

// TP-C0 / R-28: the command exists and is executable, or the test fails naming it.
func TestEdgeCheckGHShim_CommandExistsAndIsExecutable_TPC0(t *testing.T) {
	// Given the tracked command path
	// When the test starts
	// Then it exists and is executable, or this test fails naming the path
	edgeRequireArtifact(t, edgeCommandPath(t))
}

// TP-C0 / R-28: the guard itself fails and names the path for a missing command.
func TestEdgeCheckGHShim_GuardNamesAMissingCommand_TPC0(t *testing.T) {
	// Given a path that holds no command
	missing := filepath.Join(t.TempDir(), "check-gh-shim")
	// When the guard looks at it
	msg := edgeArtifactProblem(missing)
	// Then it reports a problem that names the path
	if msg == "" || !strings.Contains(msg, missing) {
		t.Errorf("guard message should name %s, got %q", missing, msg)
	}
}

// TP-C1 / R-28: the positive control.
func TestEdgeCheckGHShim_AllChecksHold_ExitsZero_TPC1(t *testing.T) {
	// Given a deployed shim byte-equal to the tracked one, a fake gh printing the
	// expected repository on the canary call and not `User` on the login call,
	// and a clone of a different repository as the working directory
	e := newEdgeFixture(t)
	// When the command runs
	res := e.run()
	// Then it exits 0, holds no token, and the canary and login calls did reach gh
	if res.exit != 0 {
		t.Errorf("exit = %d, want 0; stdout=%q stderr=%q", res.exit, res.stdout, res.stderr)
	}
	e.expectNoToken(res)
	if got := e.ghCalls(); got != 2 {
		t.Errorf("the fake gh should have served the canary call and the login call (2), served %d: %q", got, shimReadLines(e.ghCallFile))
	}
}

// TP-C2 / R-28: byte-compare.
func TestEdgeCheckGHShim_DeployedShimDiffersByOneByte_FailsByteCompare_TPC2(t *testing.T) {
	// Given TP-C1's state with the deployed shim differing by one byte
	e := newEdgeFixture(t)
	e.writeDeployed(append([]byte(shimCommittedText(t)), '#'))
	// When the command runs
	res := e.run()
	// Then it exits 1 and stderr names byte-compare
	e.expectFailure(res, 1, "byte-compare")
}

// TP-C3 / R-28: pin-canary.
func TestEdgeCheckGHShim_CanaryListsAnotherRepository_FailsPinCanary_TPC3(t *testing.T) {
	// Given TP-C1's state with a fake gh printing another repository on the canary call
	e := newEdgeFixture(t)
	e.ghCanary = edgeOtherRepo
	e.install()
	// When the command runs
	res := e.run()
	// Then it exits 1 and stderr names pin-canary
	e.expectFailure(res, 1, "pin-canary")
}

// TP-C4 / R-28: login-check.
func TestEdgeCheckGHShim_LoginCallPrintsUser_FailsLoginCheck_TPC4(t *testing.T) {
	// Given TP-C1's state with a fake gh printing `User` for `api user --jq .type`
	e := newEdgeFixture(t)
	e.ghLogin = "User"
	e.install()
	// When the command runs
	res := e.run()
	// Then it exits 1 and stderr names login-check
	e.expectFailure(res, 1, "login-check")
}

// TP-C5 / R-28, D19: preconditions.
func TestEdgeCheckGHShim_GivenCloneResolvesToExpectedRepository_ExitsTwoPreconditions_TPC5(t *testing.T) {
	// Given a given clone whose origin resolves to the expected repository
	e := newEdgeFixture(t)
	same := e.newClone("edge-same", "https://github.com/"+edgeExpectedRepo)
	same, err := filepath.EvalSymlinks(same)
	if err != nil {
		t.Fatal(err)
	}
	e.given = same
	// And a stored token for the expected repository
	stored := e.edgeSeedStored(edgeExpectedRepo, time.Now().Unix()-60, shimRandomToken(t))
	before, err := os.ReadFile(stored)
	if err != nil {
		t.Fatal(err)
	}
	// When the command runs from inside it
	res := e.run()
	// Then it exits 2, stderr names preconditions, and neither the fake gh nor the fake helper ran
	e.expectFailure(res, 2, "preconditions")
	if got := e.ghCalls(); got != 0 {
		t.Errorf("the fake gh must not run before the preconditions hold; it ran %d time(s)", got)
	}
	if got := e.helperCount(); got != 0 {
		t.Errorf("the fake helper must not run before the preconditions hold; it ran %d time(s)", got)
	}
	// And the stored file is untouched: a later check never runs
	if after, err := os.ReadFile(stored); err != nil || !bytes.Equal(before, after) {
		t.Errorf("the stored file must be byte-identical after a preconditions failure: %q, %v", after, err)
	}
}

// edgeStoredPair seeds a usable stored token for the expected repository and
// another repository's file, and returns both tokens and the other file.
func (e *edgeFixture) edgeStoredPair() (expected, other, otherPath string, otherBytes []byte) {
	e.t.Helper()
	expected, other = shimRandomToken(e.t), shimRandomToken(e.t)
	now := time.Now().Unix()
	e.edgeSeedStored(edgeExpectedRepo, now-60, expected)
	otherPath = e.edgeSeedStored(edgeOtherRepo, now-60, other)
	b, err := os.ReadFile(otherPath)
	if err != nil {
		e.t.Fatal(err)
	}
	return expected, other, otherPath, b
}

func (e *edgeFixture) edgeFailingHelper() {
	e.t.Helper()
	shimWriteExec(e.t, filepath.Join(e.bin, "sigil-helper"), "echo \"$*\" >> '"+e.helperFile+"'\nexit 1\n")
}

func (e *edgeFixture) edgeExpectUnchangedAndUnprinted(res edgeResult, path string, want []byte, tokens ...string) {
	e.t.Helper()
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		e.t.Errorf("another repository's stored file changed: %q, %v", got, err)
	}
	for _, tok := range tokens {
		if strings.Contains(res.stdout, tok) || strings.Contains(res.stderr, tok) {
			e.t.Errorf("the output holds a stored token: stdout %q stderr %q", res.stdout, res.stderr)
		}
	}
}

// TP-C7 / R-28: a stored token does not let the canary pass when nothing can mint.
func TestEdgeCheckGHShim_StoredTokenAndFailingHelper_FailsPinCanary_TPC7(t *testing.T) {
	// Control: the seed is usable. With the same failing helper the shim alone
	// takes it and does not run the helper.
	c := newEdgeFixture(t)
	c.edgeFailingHelper()
	c.edgeStoredPair()
	if res := c.shimFixture.run("api", "installation/repositories"); res.exit != 0 || c.helperCount() != 0 || c.ghCalls() != 1 {
		t.Fatalf("seed control: exit %d, helper ran %d, gh ran %d, stderr %q", res.exit, c.helperCount(), c.ghCalls(), res.stderr)
	}
	// Given a usable stored token for the expected repository, another
	// repository's file, and a failing helper
	e := newEdgeFixture(t)
	e.edgeFailingHelper()
	expected, other, otherPath, otherBytes := e.edgeStoredPair()
	// When the command runs
	res := e.run()
	// Then it exits 1 on pin-canary, prints no token, and the other file is unchanged
	e.expectFailure(res, 1, "pin-canary")
	e.edgeExpectUnchangedAndUnprinted(res, otherPath, otherBytes, expected, other)
}

// TP-C8 / R-28: the command deletes the expected repository's stored token, so
// its canary mints.
func TestEdgeCheckGHShim_StoredTokenAndWorkingHelper_MintsAndExitsZero_TPC8(t *testing.T) {
	// Given a usable stored token for the expected repository, another
	// repository's file, and a working helper
	e := newEdgeFixture(t)
	expected, other, otherPath, otherBytes := e.edgeStoredPair()
	// When the command runs
	res := e.run()
	// Then it exits 0, the helper ran once, and the other file is unchanged
	if res.exit != 0 {
		t.Errorf("exit = %d, want 0; stdout=%q stderr=%q", res.exit, res.stdout, res.stderr)
	}
	if got := e.helperCount(); got != 1 {
		t.Errorf("the fake helper ran %d time(s), want 1", got)
	}
	e.expectNoToken(res)
	e.edgeExpectUnchangedAndUnprinted(res, otherPath, otherBytes, expected, other)
}

// TP-C6 / R-28 token control (shared seeded control): a command that also
// prints the token on stderr makes the no-token scan fail. The wrapper prints
// the fake helper's token, then runs the tracked command unchanged.
func TestEdgeCheckGHShim_SeededLeakingCommand_MakesTheNoTokenScanFail_TPC6(t *testing.T) {
	// Given a command that prints the minted token to stderr before running the tracked one
	e := newEdgeFixture(t)
	leaky := filepath.Join(e.fx, "edge-leaky-command")
	shimWriteExec(t, leaky, "sigil-helper leak >&2\nexec '"+e.command+"' \"$@\"\n")
	// When it runs in the pinned form
	res := e.runCommand(leaky, edgeExpectedRepo, e.given)
	// Then the scan finds the token in stderr
	if !strings.Contains(res.stderr, e.token) {
		t.Errorf("control failed: the seeded leak did not reach stderr, so the no-token scan cannot fail; stderr=%q", res.stderr)
	}
}
