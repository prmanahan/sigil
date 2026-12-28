package main_test

// Tests of S7's one command, shim/check-gh-shim (spec R-28, plan T7).
//
// Invocation form, pinned by T7 (plan D16):
//
//	check-gh-shim <owner/repo> <clone-path>
//
// Both arguments are positional and both are required. The first is the
// repository the session is expected to be pinned to; the second is the path of
// a clone of a different repository, and the command is run from a working
// directory inside it. Exit 0 pass, 1 fail, 2 inconclusive; a non-zero exit
// names its check on stderr as a line beginning `check-gh-shim: <check>:`.
//
// Each test builds fakes (helper, real gh, fixed clock) on a PATH built from
// scratch, deploys a byte copy of the tracked shim as `gh` on that PATH, and runs
// the tracked command as a process from inside a clone of a different repository.
// The fixture's harness process sits in the expected repository's clone, as a
// session's does: a `cd` in a Bash call never moves the harness.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

const checkRel = "shim/check-gh-shim"
const checkExpected = "fixowner/fixrepo"

// The four check names R-28 lists.
var checkNames = []string{"preconditions", "byte-compare", "pin-canary", "login-check"}

type checkFx struct {
	*shimFixture
	other    string // the given clone, of a different repository
	deployed string // the deployed shim
	copyCmd  string // the committed copy of the command, made on first use
}

func checkTrackedPath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(checkRel)
	if err != nil {
		t.Fatalf("resolve %s: %v", checkRel, err)
	}
	return p
}

func newCheckFx(t *testing.T) *checkFx {
	t.Helper()
	f := newShimFixture(t)
	f.wrapTool("cmp", true)
	c := &checkFx{shimFixture: f}
	c.other = f.newClone("other", "https://github.com/otherowner/otherrepo")
	f.callDir = c.other
	c.deployed = filepath.Join(f.bin, "gh")
	if err := os.WriteFile(c.deployed, []byte(shimTrackedText(t)), 0o755); err != nil {
		t.Fatalf("deploy the shim: %v", err)
	}
	c.setCheckGH("echo "+checkExpected, "echo Bot")
	return c
}

// setCheckGH installs a fake real gh that answers the two calls the command
// makes, each by a shell fragment, and records the run count and its environment.
func (c *checkFx) setCheckGH(canary, user string) {
	c.t.Helper()
	envBin := shimMustLook(c.t, "env")
	body := "echo run >> '" + c.ghCountFile() + "'\n" +
		"'" + envBin + "' > '" + c.ghEnvFile() + "'\n" +
		"echo \"$*\" >> '" + filepath.Join(c.fx, "gh.calls") + "'\n" +
		"case \"$*\" in\n" +
		"'api installation/repositories --jq .repositories[].full_name') " + canary + " ;;\n" +
		"'api user --jq .type') " + user + " ;;\n" +
		"*) exit 9 ;;\nesac\n"
	shimWriteExec(c.t, filepath.Join(c.fx, "gh-real"), body)
}

func (c *checkFx) ghCalls() []string { return shimReadLines(filepath.Join(c.fx, "gh.calls")) }

// fixClock makes the clock the command and the shim read name one fixed instant.
func (c *checkFx) fixClock(day, stamp string) {
	c.t.Helper()
	realDate := shimMustLook(c.t, "date")
	shimWriteExec(c.t, filepath.Join(c.bin, "date"),
		"case \"$*\" in\n'-u +%Y-%m-%dT%H:%M:%SZ') echo "+stamp+" ;;\n'-u +%Y-%m-%d') echo "+day+" ;;\n*) exec '"+realDate+"' \"$@\" ;;\nesac\n")
}

func (c *checkFx) recordFile(day string) string {
	return filepath.Join(c.recordDir(), day+".log")
}

// seedReadOnlyRecord makes the day's record a regular read-only file holding line.
// The shim's append to it fails (it warns and goes on), so the file holds only the
// seed, and the command reads a regular file.
func (c *checkFx) seedReadOnlyRecord(day, line string) {
	c.t.Helper()
	if err := os.MkdirAll(c.recordDir(), 0o700); err != nil {
		c.t.Fatalf("mkdir record dir: %v", err)
	}
	if err := os.WriteFile(c.recordFile(day), []byte(line), 0o400); err != nil {
		c.t.Fatalf("seed record: %v", err)
	}
}

// fixClockSteps makes the clock name one day, and answers the first date-and-time
// question (the command's start) with first and every later one (the shim's record
// line) with later.
func (c *checkFx) fixClockSteps(day, first, later string) {
	c.t.Helper()
	counter := filepath.Join(c.fx, "clock.count")
	body := "case \"$*\" in\n'-u +%Y-%m-%d') echo " + day + " ;;\n" +
		"'-u +%Y-%m-%dT%H:%M:%SZ')\n  n=0\n  [ -f '" + counter + "' ] && read n < '" + counter + "'\n" +
		"  n=$((n + 1))\n  echo \"$n\" > '" + counter + "'\n" +
		"  if [ \"$n\" -eq 1 ]; then echo " + first + "; else echo " + later + "; fi ;;\n" +
		"*) exec '" + shimMustLook(c.t, "date") + "' \"$@\" ;;\nesac\n"
	shimWriteExec(c.t, filepath.Join(c.bin, "date"), body)
}

// commandCopy places a copy of the command and a copy of the tracked shim beside it
// in a fresh directory. With gitInit the directory is a git repository holding a
// commit of exactly the files named in commit.
func (c *checkFx) commandCopy(name string, gitInit bool, commit ...string) string {
	c.t.Helper()
	dir := filepath.Join(c.fx, "copies", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.t.Fatal(err)
	}
	files := map[string]string{"check-gh-shim": mustRead(c.t, checkTrackedPath(c.t)), "gh": shimTrackedText(c.t)}
	for n, text := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), 0o755); err != nil {
			c.t.Fatal(err)
		}
	}
	if gitInit {
		shimGitRun(c.t, dir, "init", "-q")
		if len(commit) > 0 {
			shimGitRun(c.t, dir, append([]string{"add"}, commit...)...)
			shimGitRun(c.t, dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "fixture")
		}
	}
	return filepath.Join(dir, "check-gh-shim")
}

func (c *checkFx) runCmd(path string, args ...string) shimResult {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = c.callDir
	cmd.Env = c.environ()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	res := shimResult{stdout: out.String(), stderr: errb.String()}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.exit = ee.ExitCode()
		return res
	}
	if err != nil {
		c.t.Fatalf("run %s: %v", path, err)
	}
	return res
}

// committedCmd is the command run by every test but the one real-path test: a copy
// of the script beside a committed copy of the shim, in a fresh repository. The
// command compares the deployed gh with HEAD's gh beside itself, so running the
// repo's own script beside the repo's own shim/gh would turn every test red on any
// uncommitted edit to shim/gh, whatever the test is about.
func (c *checkFx) committedCmd() string {
	c.t.Helper()
	if c.copyCmd == "" {
		c.copyCmd = c.commandCopy("committed", true, "check-gh-shim", "gh")
	}
	return c.copyCmd
}

func (c *checkFx) check() shimResult {
	c.t.Helper()
	return c.runCmd(c.committedCmd(), checkExpected, c.other)
}

// checkReal runs the repo's own script beside the repo's own shim/gh. Only the
// test whose claim is that pair uses it.
func (c *checkFx) checkReal() shimResult {
	c.t.Helper()
	return c.runCmd(checkTrackedPath(c.t), checkExpected, c.other)
}

// expectCheck asserts the exit status and that stderr names exactly this check,
// as one line beginning `check-gh-shim: <name>:`, and no other check.
func expectCheck(t *testing.T, res shimResult, exit int, name string) {
	t.Helper()
	if res.exit != exit {
		t.Errorf("exit = %d, want %d; stderr=%q", res.exit, exit, res.stderr)
	}
	for _, n := range checkNames {
		count := 0
		for _, l := range strings.Split(res.stderr, "\n") {
			if strings.HasPrefix(l, "check-gh-shim: "+n+":") {
				count++
			}
		}
		want := 0
		if n == name {
			want = 1
		}
		if count != want {
			t.Errorf("stderr holds %d line(s) beginning %q, want %d; stderr=%q", count, "check-gh-shim: "+n+":", want, res.stderr)
		}
	}
}

func expectNoShimCall(t *testing.T, c *checkFx) {
	t.Helper()
	if n := c.ghRuns(); n != 0 {
		t.Errorf("the fake gh ran %d time(s); no shim call was allowed", n)
	}
	if calls := c.helperCalls(); len(calls) != 0 {
		t.Errorf("the fake helper was called: %q", calls)
	}
	if recs := c.records(); len(recs) != 0 {
		t.Errorf("a record line was written: %q", recs)
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(b)
}

// checkGitOut runs git in dir with the scrubbed environment shimGitRun uses and
// returns its trimmed stdout.
func checkGitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	gitBin := shimMustLook(t, "git")
	cmd := exec.Command(gitBin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + filepath.Dir(gitBin) + ":/usr/bin:/bin", "HOME=" + t.TempDir(), "GIT_CONFIG_NOSYSTEM=1"}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v in %s: %v", args, dir, err)
	}
	return strings.TrimSpace(string(out))
}

// R-28, positive control: fakes that behave correctly give exit 0, and both
// checks that call the shim did call it.
func TestCheck_R28_FakesThatBehave_ExitZero(t *testing.T) {
	// Given a deployed shim equal to the tracked one, a fake gh printing the expected
	// repository on the canary call and Bot on the login call, and a working
	// directory inside a clone of a different repository
	c := newCheckFx(t)
	// When the command runs
	res := c.check()
	// Then it exits 0 and both calls went through the shim, the canary first
	if res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
	want := []string{"api installation/repositories --jq .repositories[].full_name", "api user --jq .type"}
	got := c.ghCalls()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("gh calls = %q, want %q", got, want)
	}
	calls := c.helperCalls()
	if len(calls) != 1 {
		t.Fatalf("helper calls = %d, want 1 (the canary mints, the login call reuses)", len(calls))
	}
	for _, call := range calls {
		if fmt.Sprint(call) != fmt.Sprint([]string{"token", "--landing", checkExpected}) {
			t.Errorf("helper argv = %q, want token --landing %s", call, checkExpected)
		}
	}
}

// R-28, the real-path claim: the repo's own command, run in place from its own shim
// directory, passes against a deployed copy of HEAD's shim/gh. It is the only
// in-gate run of ls-tree from a subdirectory of the real repository, and it reads
// HEAD, not the working file, so it is red only when shim/gh is not committed.
func TestCheck_R28_TheShippedPairInACommittedCheckout_ExitZero(t *testing.T) {
	c := newCheckFx(t)
	// HEAD's bytes, not the working file, so an uncommitted edit to shim/gh does not
	// make this red: what it pins is the in-place run of the real script.
	if err := os.WriteFile(c.deployed, []byte(shimCommittedText(t)), 0o755); err != nil {
		t.Fatal(err)
	}
	if res := c.checkReal(); res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
}

// R-28: a working directory below the clone's root is still inside the clone.
func TestCheck_R28_WorkingDirectoryBelowTheCloneRoot_ExitZero(t *testing.T) {
	c := newCheckFx(t)
	sub := filepath.Join(c.other, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	c.callDir = sub
	if res := c.check(); res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
}

// R-28 byte-compare: a deployed copy differing by one byte exits 1 naming
// byte-compare, before any shim call. The one-byte difference is a property over
// positions: a flip at each of many offsets, an appended byte, a dropped byte.
func TestCheck_R28_OneByteDifference_ExitsOneByteCompare(t *testing.T) {
	tracked := []byte(shimTrackedText(t))
	variants := map[string][]byte{}
	for i := 0; i < 12; i++ {
		off := (len(tracked) - 1) * i / 11
		b := append([]byte(nil), tracked...)
		b[off] ^= 0x01
		variants[fmt.Sprintf("flip@%d", off)] = b
	}
	variants["append"] = append(append([]byte(nil), tracked...), '\n')
	variants["drop-last"] = append([]byte(nil), tracked[:len(tracked)-1]...)
	names := make([]string, 0, len(variants))
	for n := range variants {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t.Run(n, func(t *testing.T) {
			c := newCheckFx(t)
			if err := os.WriteFile(c.deployed, variants[n], 0o755); err != nil {
				t.Fatal(err)
			}
			res := c.check()
			expectCheck(t, res, 1, "byte-compare")
			expectNoShimCall(t, c)
		})
	}
}

// R-28 byte-compare: no gh on PATH cannot be compared, and fails closed.
func TestCheck_R28_NoGhOnPath_ExitsOneByteCompare(t *testing.T) {
	c := newCheckFx(t)
	if err := os.Remove(c.deployed); err != nil {
		t.Fatal(err)
	}
	res := c.check()
	expectCheck(t, res, 1, "byte-compare")
	expectNoShimCall(t, c)
}

// R-28 preconditions: each condition that must hold, broken alone, exits 2
// naming preconditions before any shim call.
func TestCheck_R28_PreconditionBroken_ExitsTwoBeforeAnyShimCall(t *testing.T) {
	cases := []struct {
		name   string
		breaks func(t *testing.T, c *checkFx)
	}{
		{"given clone is the expected repository", func(t *testing.T, c *checkFx) {
			shimGitRun(t, c.other, "remote", "set-url", "origin", "https://github.com/"+checkExpected)
		}},
		{"given clone is the expected repository, other case and .git", func(t *testing.T, c *checkFx) {
			shimGitRun(t, c.other, "remote", "set-url", "origin", "https://github.com/FixOwner/FixRepo.git")
		}},
		{"working directory outside the given clone", func(t *testing.T, c *checkFx) {
			c.callDir = c.root
		}},
		{"working directory in another clone", func(t *testing.T, c *checkFx) {
			c.callDir = c.newClone("third", "https://github.com/thirdowner/thirdrepo")
		}},
		{"given clone has no origin", func(t *testing.T, c *checkFx) {
			shimGitRun(t, c.other, "remote", "remove", "origin")
		}},
		{"given clone's origin is not https github.com", func(t *testing.T, c *checkFx) {
			shimGitRun(t, c.other, "remote", "set-url", "origin", "git@github.com:otherowner/otherrepo.git")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newCheckFx(t)
			tc.breaks(t, c)
			res := c.check()
			expectCheck(t, res, 2, "preconditions")
			expectNoShimCall(t, c)
		})
	}
}

// R-28 preconditions: the given path is not a clone at all.
func TestCheck_R28_GivenPathIsNotAClone_ExitsTwo(t *testing.T) {
	c := newCheckFx(t)
	notClone := filepath.Join(c.root, "plain")
	if err := os.MkdirAll(notClone, 0o755); err != nil {
		t.Fatal(err)
	}
	res := c.runCmd(c.committedCmd(), checkExpected, notClone)
	expectCheck(t, res, 2, "preconditions")
	expectNoShimCall(t, c)
}

// R-28: preconditions come first. With a byte-different deployed copy and a broken
// precondition together, the result is inconclusive, not failed.
func TestCheck_R28_PreconditionsPrecedeByteCompare(t *testing.T) {
	c := newCheckFx(t)
	if err := os.WriteFile(c.deployed, []byte(shimTrackedText(t)+"#\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c.callDir = c.root
	res := c.check()
	expectCheck(t, res, 2, "preconditions")
	expectNoShimCall(t, c)
}

// R-28: an argument shape other than two well-formed inputs is inconclusive,
// a property over a set of malformed shapes, and nothing runs.
func TestCheck_R28_MalformedArguments_ExitTwo(t *testing.T) {
	bad := func(clone string) [][]string {
		return [][]string{
			{},
			{checkExpected},
			{checkExpected, clone, "extra"},
			{"", clone},
			{"owner", clone},
			{"a/b/c", clone},
			{"/b", clone},
			{"a/", clone},
			{"-x/y", clone},
			{"a/..", clone},
			{"./y", clone},
			{"a b/c", clone},
			{"a/b\nc/d", clone},
			{"a/b;c", clone},
			{checkExpected, ""},
			{checkExpected, clone + "-no-such-dir"},
		}
	}
	for i := range bad("x") {
		t.Run(fmt.Sprintf("shape-%d", i), func(t *testing.T) {
			c := newCheckFx(t)
			res := c.runCmd(c.committedCmd(), bad(c.other)[i]...)
			expectCheck(t, res, 2, "preconditions")
			expectNoShimCall(t, c)
		})
	}
}

// R-28 pin-canary: each way the canary call can be wrong exits 1 naming
// pin-canary, with the login call not reached.
func TestCheck_R28_CanaryWrong_ExitsOnePinCanary(t *testing.T) {
	cases := []struct{ name, canary string }{
		{"another repository", "echo otherowner/otherrepo"},
		{"expected and another", "echo " + checkExpected + "; echo otherowner/otherrepo"},
		{"expected twice", "echo " + checkExpected + "; echo " + checkExpected},
		{"expected then a blank line", "echo " + checkExpected + "; echo"},
		{"nothing", "true"},
		{"expected but non-zero exit", "echo " + checkExpected + "; exit 1"},
		{"expected with a trailing space", "echo '" + checkExpected + " '"},
		{"expected in another case", "echo FixOwner/FixRepo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newCheckFx(t)
			c.setCheckGH(tc.canary, "echo Bot")
			res := c.check()
			expectCheck(t, res, 1, "pin-canary")
			if n := c.ghRuns(); n != 1 {
				t.Errorf("gh ran %d time(s), want exactly the canary call", n)
			}
		})
	}
}

// R-28 pin-canary: a failing helper with an expected-repository minted line
// seeded into the record still exits 1, naming pin-canary. The record alone does
// not decide.
func TestCheck_R28_FailingHelperWithSeededMintedLine_ExitsOnePinCanary(t *testing.T) {
	c := newCheckFx(t)
	c.fixClock("2030-01-01", "2030-01-01T00:00:00Z")
	if err := os.MkdirAll(c.recordDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	seed := "2030-01-01T00:00:00Z\t" + checkExpected + "\tnarrowed\tminted\t1\n"
	if err := os.WriteFile(c.recordFile("2030-01-01"), []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}
	c.setHelper("exit 1")
	res := c.check()
	expectCheck(t, res, 1, "pin-canary")
	if n := c.ghRuns(); n != 0 {
		t.Errorf("the fake gh ran %d time(s) with a failing helper", n)
	}
}

// R-28 pin-canary: the expected repository's stored token is deleted first, so a
// usable one cannot stand in for a mint. Another repository's file is untouched.
// Control: a copy without the deletion passes a failing helper's call to gh and
// fails for want of a minted line with a working one.
func TestCheck_R28_TheStoredTokenIsDeletedBeforeTheCanary(t *testing.T) {
	seed := func(c *checkFx) (string, string) {
		c.fixEpoch(shimNow)
		c.seedStored(checkExpected, shimStoredLine(shimNow-60, checkExpected, "stored-expected"))
		other := c.seedStored("otherowner/otherrepo", shimStoredLine(shimNow-60, "otherowner/otherrepo", "stored-other"))
		return other, mustRead(c.t, other)
	}
	untouched := func(t *testing.T, p, want string) {
		t.Helper()
		if got := mustRead(t, p); got != want {
			t.Errorf("another repository's stored token changed: %q", got)
		}
	}
	t.Run("a failing helper exits 1 on pin-canary", func(t *testing.T) {
		c := newCheckFx(t)
		other, before := seed(c)
		c.setHelper("exit 1")
		res := c.check()
		expectCheck(t, res, 1, "pin-canary")
		if n := c.ghRuns(); n != 0 {
			t.Errorf("gh ran %d time(s) on a stored token", n)
		}
		if strings.Contains(res.stdout+res.stderr, "stored-") {
			t.Errorf("the command printed a stored token")
		}
		untouched(t, other, before)
	})
	t.Run("a working helper exits 0 and ran once", func(t *testing.T) {
		c := newCheckFx(t)
		other, before := seed(c)
		if res := c.check(); res.exit != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
		}
		if n := len(c.helperCalls()); n != 1 {
			t.Errorf("helper ran %d times, want 1", n)
		}
		untouched(t, other, before)
	})
	t.Run("control: a copy without the deletion does not mint", func(t *testing.T) {
		c := newCheckFx(t)
		seed(c)
		dir := filepath.Dir(c.committedCmd())
		p := filepath.Join(dir, "check-gh-shim")
		text := shimEdit(t, mustRead(t, p), [2]string{checkDeleteLine, strings.Replace(checkDeleteLine, "command rm", "true", 1)})
		if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
		expectCheck(t, c.check(), 1, "pin-canary")
		if n := len(c.helperCalls()); n != 0 {
			t.Errorf("the copy should reuse, helper ran %d times", n)
		}
	})
	t.Run("a path that cannot be deleted exits 1 on pin-canary before any shim call", func(t *testing.T) {
		c := newCheckFx(t)
		if err := os.MkdirAll(c.storedPath(checkExpected), 0o700); err != nil {
			t.Fatal(err)
		}
		res := c.check()
		expectCheck(t, res, 1, "pin-canary")
		if !strings.Contains(res.stderr, "could not be deleted") {
			t.Errorf("stderr should give the deletion as the reason, got %q", res.stderr)
		}
		expectNoShimCall(t, c)
	})
	t.Run("an earlier check that fails deletes nothing", func(t *testing.T) {
		c := newCheckFx(t)
		c.seedStored(checkExpected, "kept\n")
		if err := os.WriteFile(c.deployed, []byte(shimTrackedText(t)+"#\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		expectCheck(t, c.check(), 1, "byte-compare")
		if got := mustRead(t, c.storedPath(checkExpected)); got != "kept\n" {
			t.Errorf("the stored file changed: %q", got)
		}
	})
}

// The start of the command's deletion line, for the control copy.
const checkDeleteLine = `command rm -f -- "$HOME/.cache/sigil/gh-shim/`

// R-28 pin-canary: the corroborating minted line must be stamped at or after the
// command's start. The shim's own line, written during the call, carries the
// clock's second reading; the command's start is the first. A line earlier than
// the start does not count; one at the start, or later, does.
func TestCheck_R28_CorroboratingLineMustNotBeOlderThanTheStart(t *testing.T) {
	run := func(t *testing.T, start, shimStamp string) shimResult {
		c := newCheckFx(t)
		c.fixClockSteps("2030-01-01", start, shimStamp)
		return c.check()
	}
	t.Run("older", func(t *testing.T) {
		expectCheck(t, run(t, "2030-01-01T00:00:05Z", "2030-01-01T00:00:04Z"), 1, "pin-canary")
	})
	for name, stamps := range map[string][2]string{
		"exactly at the start": {"2030-01-01T00:00:05Z", "2030-01-01T00:00:05Z"},
		"after the start":      {"2030-01-01T00:00:05Z", "2030-01-01T00:00:06Z"},
	} {
		t.Run(name, func(t *testing.T) {
			if res := run(t, stamps[0], stamps[1]); res.exit != 0 {
				t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
			}
		})
	}
}

// R-28 pin-canary: a line for a different repository, or an outcome other than
// minted, does not corroborate. The seed is a regular read-only file, so the shim
// writes no line of its own; the control shows the same seed with a good line
// corroborates, so the two refusals are about the line and not the harness.
func TestCheck_R28_CorroborationNeedsMintedLineForTheExpectedRepository(t *testing.T) {
	run := func(t *testing.T, line string) shimResult {
		c := newCheckFx(t)
		c.fixClock("2030-01-01", "2030-01-01T00:00:00Z")
		c.seedReadOnlyRecord("2030-01-01", line)
		return c.check()
	}
	t.Run("control: the expected repository, minted", func(t *testing.T) {
		if res := run(t, "2030-01-01T00:00:00Z\t"+checkExpected+"\tnarrowed\tminted\t1\n"); res.exit != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
		}
	})
	for name, line := range map[string]string{
		"other repository": "2030-01-01T00:00:00Z\totherowner/otherrepo\tnarrowed\tminted\t1\n",
		"other outcome":    "2030-01-01T00:00:00Z\t" + checkExpected + "\tnone\tmint-failed\t1\n",
	} {
		t.Run(name, func(t *testing.T) {
			expectCheck(t, run(t, line), 1, "pin-canary")
		})
	}
}

// R-28 pin-canary: a record path that is a symlink, or anything but a regular
// file, is no corroboration (the shim refuses to write one), though the call's
// own output is correct and the symlink's target holds a good line.
func TestCheck_R28_RecordPathSymlinkOrNonRegular_ExitsOnePinCanary(t *testing.T) {
	good := "2030-01-01T00:00:00Z\t" + checkExpected + "\tnarrowed\tminted\t1\n"
	t.Run("symlink to a file holding a good line", func(t *testing.T) {
		c := newCheckFx(t)
		c.fixClock("2030-01-01", "2030-01-01T00:00:00Z")
		seed := filepath.Join(c.fx, "seed.log")
		if err := os.WriteFile(seed, []byte(good), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(c.recordDir(), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(seed, c.recordFile("2030-01-01")); err != nil {
			t.Fatal(err)
		}
		expectCheck(t, c.check(), 1, "pin-canary")
	})
	t.Run("directory", func(t *testing.T) {
		c := newCheckFx(t)
		c.fixClock("2030-01-01", "2030-01-01T00:00:00Z")
		if err := os.MkdirAll(c.recordFile("2030-01-01"), 0o700); err != nil {
			t.Fatal(err)
		}
		expectCheck(t, c.check(), 1, "pin-canary")
	})
}

// R-28 pin-canary, fail closed: a clock that does not print a UTC date-and-time
// is no reference for "at or after the start", and an empty start would let every
// old line corroborate. Each shape fails, though the call's output is right and a
// line for the expected repository (seeded read-only) is in the record. The seed is
// stamped with the row's own shape, so with the shape check deleted the string
// comparison the command falls back on (`stamp >= start`) holds for every row and
// every row corroborates: no row passes for want of a corroborating line.
func TestCheck_R28_ClockNotAUTCTime_ExitsOnePinCanary(t *testing.T) {
	shapes := map[string]string{
		"empty":            "",
		"numeric offset":   "2030-01-01T00:00:00+0000",
		"space separator":  "2030-01-01 00:00:00",
		"date only":        "2030-01-01",
		"trailing space":   "2030-01-01T00:00:00Z ",
		"letters":          "now",
		"lowercase suffix": "2030-01-01T00:00:00z",
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			c := newCheckFx(t)
			realDate := shimMustLook(t, "date")
			shimWriteExec(t, filepath.Join(c.bin, "date"),
				"case \"$*\" in\n'-u +%Y-%m-%d') echo 2030-01-01 ;;\n'-u +%Y-%m-%dT%H:%M:%SZ') printf '%s\\n' '"+shape+"' ;;\n*) exec '"+realDate+"' \"$@\" ;;\nesac\n")
			c.seedReadOnlyRecord("2030-01-01", shape+"\t"+checkExpected+"\tnarrowed\tminted\t1\n")
			expectCheck(t, c.check(), 1, "pin-canary")
		})
	}
}

// R-28 pin-canary, fail closed: the end reading of the day is a path component, so
// a reading that is not dddd-dd-dd fails, though the start's day holds a good line
// and the call's output is right. Without the check the bad day names a file that
// does not exist, the loop finds the good line in the start's day, and the command
// passes.
func TestCheck_R28_EndDayNotADate_ExitsOnePinCanary(t *testing.T) {
	shapes := map[string]string{
		"empty":            "",
		"path traversal":   "../../x",
		"letters":          "today",
		"trailing space":   "2030-01-01 ",
		"short":            "2030-1-01",
		"slash":            "2030/01/01",
		"digits and a dot": "2030-01-0.",
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			c := newCheckFx(t)
			realDate := shimMustLook(t, "date")
			shimWriteExec(t, filepath.Join(c.bin, "date"),
				"case \"$*\" in\n'-u +%Y-%m-%d') printf '%s\\n' '"+shape+"' ;;\n'-u +%Y-%m-%dT%H:%M:%SZ') echo 2030-01-01T00:00:00Z ;;\n*) exec '"+realDate+"' \"$@\" ;;\nesac\n")
			c.seedReadOnlyRecord("2030-01-01", "2030-01-01T00:00:00Z\t"+checkExpected+"\tnarrowed\tminted\t1\n")
			expectCheck(t, c.check(), 1, "pin-canary")
		})
	}
}

// R-28 pin-canary: a call that crosses UTC midnight the other way, where the shim
// writes its line to the start's day and the end reading is already the next day,
// still corroborates from the start's day's file. Dropping the start's day from the
// days read fails this and not the test below.
func TestCheck_R28_ShimWritesStartDayEndReadingNextDay_StillCorroborates(t *testing.T) {
	c := newCheckFx(t)
	counter := filepath.Join(c.fx, "day.count")
	shimWriteExec(t, filepath.Join(c.bin, "date"),
		"case \"$*\" in\n'-u +%Y-%m-%dT%H:%M:%SZ') echo "+shimDayA+"T00:00:00Z ;;\n"+
			"'-u +%Y-%m-%d')\n  n=0\n  [ -f '"+counter+"' ] && read n < '"+counter+"'\n  n=$((n + 1))\n  echo \"$n\" > '"+counter+"'\n"+
			"  if [ \"$n\" -eq 1 ]; then echo "+shimDayA+"; else echo "+shimDayB+"; fi ;;\n"+
			"*) exec '"+shimMustLook(t, "date")+"' \"$@\" ;;\nesac\n")
	res := c.check()
	if res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
	if b, err := os.ReadFile(c.recordFile(shimDayA)); err != nil || !strings.Contains(string(b), "\t"+checkExpected+"\tnarrowed\tminted\t") {
		t.Errorf("the record for the start's day should hold the minted line, got %q (err %v)", b, err)
	}
}

// R-28 pin-canary: a call that crosses UTC midnight still corroborates. The fake
// clock answers the command's start with day A and every later reading with day B,
// so the shim writes its line to B's file; the command reads both days.
func TestCheck_R28_CallCrossingUTCMidnight_StillCorroborates(t *testing.T) {
	c := newCheckFx(t)
	c.installMidnightDate()
	res := c.check()
	if res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
	if _, err := os.Stat(c.recordFile(shimDayA)); err == nil {
		t.Errorf("the record for the start's day exists; the fixture did not cross midnight")
	}
	if b, err := os.ReadFile(c.recordFile(shimDayB)); err != nil || !strings.Contains(string(b), "\t"+checkExpected+"\tnarrowed\tminted\t") {
		t.Errorf("the record for the end's day should hold the minted line, got %q (err %v)", b, err)
	}
}

// R-28 byte-compare: the deployed gh must be a copy, not the tracked file. A gh
// deployed as a link to the tracked shim takes every later working-tree edit live
// with no commit, and the command reached through a symlink in the deployed
// directory would read HEAD from that directory's repository, which is not this
// one. Both ways of getting there fail: the command symlinked into the deployed
// directory, and the deployed gh a symlink to the tracked shim.
func TestCheck_R28_ReferenceIsTheDeployedFile_ExitsOneByteCompare(t *testing.T) {
	t.Run("command symlinked into the deployed directory", func(t *testing.T) {
		c := newCheckFx(t)
		link := filepath.Join(c.bin, "check-gh-shim")
		if err := os.Symlink(c.committedCmd(), link); err != nil {
			t.Fatal(err)
		}
		res := c.runCmd(link, checkExpected, c.other)
		expectCheck(t, res, 1, "byte-compare")
		if !strings.Contains(res.stderr, "same file") {
			t.Errorf("stderr should say the two are the same file, got %q", res.stderr)
		}
		expectNoShimCall(t, c)
	})
	t.Run("deployed gh a symlink to the tracked shim", func(t *testing.T) {
		c := newCheckFx(t)
		if err := os.Remove(c.deployed); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(filepath.Dir(c.committedCmd()), "gh"), c.deployed); err != nil {
			t.Fatal(err)
		}
		res := c.check()
		expectCheck(t, res, 1, "byte-compare")
		if !strings.Contains(res.stderr, "same file") {
			t.Errorf("stderr should say the two are the same file, got %q", res.stderr)
		}
		expectNoShimCall(t, c)
	})
}

// R-28 (lead ruling, level 5, reading "tracked"): the reference is the text
// committed at HEAD for the gh beside the command, compared as raw bytes with the
// deployed gh. Each row below leaves the deployed copy byte-equal to what the
// working tree or the index shows, and not to what HEAD holds (or leaves git
// unable to say), and must fail byte-compare before any shim call. The rows that
// make git report the file clean while it differs (assume-unchanged, skip-worktree,
// a CRLF working copy under core.autocrlf=input) are the ones a "git diff" of the
// working tree cannot see.
func TestCheck_R28_ReferenceNotTheCommittedText_ExitsOneByteCompare(t *testing.T) {
	edited := shimTrackedText(t) + "# uncommitted edit\n"
	crlf := strings.ReplaceAll(shimTrackedText(t), "\n", "\r\n")
	writeGh := func(t *testing.T, dir, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The three branches of the check that refuse in this test, by their reason text.
	const (
		reasonBytes = "is not byte-identical to the committed shim"
		reasonMode  = "is not a regular file committed at HEAD"
		reasonGit   = "could not read HEAD's entry"
	)
	// substitute leaves HEAD at the original commit and a replace ref in place that
	// makes git report a commit holding edited as the shim's text. what is "commit"
	// or "tree": the object the ref replaces.
	substitute := func(t *testing.T, dir, what string) string {
		writeGh(t, dir, edited)
		shimGitRun(t, dir, "add", "gh")
		shimGitRun(t, dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "substitute")
		suffix := ""
		if what == "tree" {
			suffix = "^{tree}"
		}
		sub := checkGitOut(t, dir, "rev-parse", "HEAD"+suffix)
		orig := checkGitOut(t, dir, "rev-parse", "HEAD~1"+suffix)
		shimGitRun(t, dir, "reset", "-q", "--hard", "HEAD~1")
		shimGitRun(t, dir, "replace", orig, sub)
		return edited
	}
	cases := []struct {
		name    string
		gitInit bool
		commit  []string
		// reason is the part of the stderr line that names the branch that refused, so
		// a row cannot pass on a refusal from a different branch of the check.
		reason string
		// setup runs in the command's directory after the copy is made and returns
		// the text to deploy as gh.
		setup func(t *testing.T, dir string) string
	}{
		{"edited after the commit", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			writeGh(t, dir, edited)
			return edited
		}},
		{"never committed", true, []string{"check-gh-shim"}, reasonMode, nil},
		{"staged, never committed", true, []string{"check-gh-shim"}, reasonMode, func(t *testing.T, dir string) string {
			shimGitRun(t, dir, "add", "gh")
			return shimTrackedText(t)
		}},
		{"edited and staged, not committed", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			writeGh(t, dir, edited)
			shimGitRun(t, dir, "add", "gh")
			return edited
		}},
		{"edited under assume-unchanged", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			shimGitRun(t, dir, "update-index", "--assume-unchanged", "gh")
			writeGh(t, dir, edited)
			return edited
		}},
		{"edited under skip-worktree", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			shimGitRun(t, dir, "update-index", "--skip-worktree", "gh")
			writeGh(t, dir, edited)
			return edited
		}},
		{"CRLF copy under core.autocrlf=input", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			shimGitRun(t, dir, "config", "core.autocrlf", "input")
			writeGh(t, dir, crlf)
			return crlf
		}},
		{"HEAD holds a symlink, not a file", true, nil, reasonMode, func(t *testing.T, dir string) string {
			if err := os.Remove(filepath.Join(dir, "gh")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "gh.real"), []byte(shimTrackedText(t)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("gh.real", filepath.Join(dir, "gh")); err != nil {
				t.Fatal(err)
			}
			shimGitRun(t, dir, "add", "check-gh-shim", "gh", "gh.real")
			shimGitRun(t, dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "fixture")
			return shimTrackedText(t)
		}},
		{"HEAD holds a symlink whose text is the deployed bytes", true, nil, reasonMode, func(t *testing.T, dir string) string {
			if err := os.Remove(filepath.Join(dir, "gh")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "gh.real"), []byte(shimTrackedText(t)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("gh.real", filepath.Join(dir, "gh")); err != nil {
				t.Fatal(err)
			}
			shimGitRun(t, dir, "add", "check-gh-shim", "gh", "gh.real")
			shimGitRun(t, dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "fixture")
			// A symlink blob is its target text, so deploying that text makes the
			// object ids equal: only the mode check can refuse this row.
			return "gh.real"
		}},
		{"not a git repository", false, nil, reasonGit, nil},
		{"git replace of HEAD's commit", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			return substitute(t, dir, "commit")
		}},
		{"git replace of HEAD's tree", true, []string{"check-gh-shim", "gh"}, reasonBytes, func(t *testing.T, dir string) string {
			return substitute(t, dir, "tree")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newCheckFx(t)
			cmdPath := c.commandCopy("ref", tc.gitInit, tc.commit...)
			deployed := shimTrackedText(t)
			if tc.setup != nil {
				deployed = tc.setup(t, filepath.Dir(cmdPath))
			}
			if err := os.WriteFile(c.deployed, []byte(deployed), 0o755); err != nil {
				t.Fatal(err)
			}
			res := c.runCmd(cmdPath, checkExpected, c.other)
			expectCheck(t, res, 1, "byte-compare")
			expectNoShimCall(t, c)
		})
	}
	t.Run("control: committed and clean", func(t *testing.T) {
		c := newCheckFx(t)
		cmdPath := c.commandCopy("ref", true, "check-gh-shim", "gh")
		if res := c.runCmd(cmdPath, checkExpected, c.other); res.exit != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
		}
	})
	// The same fixture machinery with a clean tree, run under each hiding state with
	// the deployed copy equal to HEAD, must pass: the rows above fail for the
	// deployed text differing from HEAD, not for the state itself.
	for name, hide := range map[string][]string{
		"control: assume-unchanged, unedited": {"update-index", "--assume-unchanged", "gh"},
		"control: skip-worktree, unedited":    {"update-index", "--skip-worktree", "gh"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCheckFx(t)
			cmdPath := c.commandCopy("ref", true, "check-gh-shim", "gh")
			shimGitRun(t, filepath.Dir(cmdPath), hide...)
			if res := c.runCmd(cmdPath, checkExpected, c.other); res.exit != 0 {
				t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
			}
		})
	}
}

// Hardening: an exported shell function named for a command the script's decisions
// ride on must not replace it (bash imports BASH_FUNC_name%%; dash does not).
// Each row hijacks one command and asserts the outcome the unhijacked script gives.
func TestCheck_Hardening_ExportedFunctionCannotReplaceACommandADecisionRidesOn(t *testing.T) {
	if !shShellImportsFunctions(t) {
		t.Skip("/bin/sh does not import exported functions (dash), so there is nothing to replace")
	}
	// git_clean's awk lists the GIT_ variables to unset, and prints a sentinel last. A
	// function printing only the sentinel lists none, so an injected GIT_DIR would stay
	// in force and re-point every git read: here at a clone of the EXPECTED repository,
	// which the unhijacked script never reads, so reading it makes the run inconclusive.
	t.Run("awk in git_clean cannot leave GIT_DIR in force", func(t *testing.T) {
		c := newCheckFx(t)
		decoy := c.newClone("decoy", "https://github.com/"+checkExpected)
		c.setEnv("GIT_DIR", filepath.Join(decoy, ".git"))
		c.setEnv("BASH_FUNC_awk%%", "() { printf '%s\\n' '--end--'; }")
		res := c.check()
		if res.exit != 0 {
			t.Fatalf("exit = %d, want 0 (the decoy repository must not be read); stderr=%q", res.exit, res.stderr)
		}
	})
	// lower folds both repository names to compare them. A function that returns its
	// input unfolded makes a clone of the expected repository, spelled in another case,
	// look like a different repository, and the canary would run without a pin to test.
	t.Run("tr in lower cannot hide a clone of the expected repository", func(t *testing.T) {
		c := newCheckFx(t)
		c.other = c.newClone("samecase", "https://github.com/FIXOWNER/FIXREPO")
		c.callDir = c.other
		c.setEnv("BASH_FUNC_tr%%", "() { cat; }")
		res := c.check()
		expectCheck(t, res, 2, "preconditions")
		// The reason, not only the check name: a failed `lower` ends in the
		// 'could not be compared' inconclusive under the same name.
		if !strings.Contains(res.stderr, "is a clone of the expected repository") {
			t.Errorf("stderr lacks the same-repository reason; stderr=%q", res.stderr)
		}
		expectNoShimCall(t, c)
	})
}

// FD-7: the command's own calls through the shim must not carry the caller's
// GODEBUG: this verifier passes the canary call's stderr through, and
// GODEBUG=http2debug=2 makes Go's HTTP client log to stderr.
func TestCheck_R28_GODEBUGDoesNotReachGH(t *testing.T) {
	c := newCheckFx(t)
	c.setEnv("GODEBUG", "http2debug=2")
	if res := c.check(); res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
	if v, ok := c.ghEnv()["GODEBUG"]; ok {
		t.Errorf("gh inherited GODEBUG=%q from the caller", v)
	}
}

// R-28 login-check: gh's own stderr on the login call is dropped, but the shim's
// own lines (prefix `gh shim:`, here its volume warning, which that call is the
// one to trigger) reach the command's stderr.
func TestCheck_R28_LoginCall_ShimLinesPassThroughAndGHErrorsDoNot(t *testing.T) {
	c := newCheckFx(t)
	c.fixClock("2030-01-01", "2030-01-01T00:00:00Z")
	// 180 minted lines: the canary's is the 181st, the login call's the 182nd.
	// The canary's gh removes the stored token, so the login call mints too.
	c.seedMintedOn("2030-01-01", 180)
	c.setCheckGH("echo "+checkExpected+"; '"+shimMustLook(t, "rm")+"' '"+c.storedPath(checkExpected)+"'", "echo 'gh: login error line' >&2; echo Bot")
	res := c.check()
	if res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
	if lines := shimLinesWith(res.stderr, "gh shim: volume warning:"); len(lines) != 1 {
		t.Errorf("stderr should carry the shim's volume warning once, got %q (stderr %q)", lines, res.stderr)
	}
	if strings.Contains(res.stderr, "gh: login error line") {
		t.Errorf("gh's own stderr line on the login call reached stderr: %q", res.stderr)
	}
}

// R-28 login-check: fd 4 carries the status around the filter and is closed for gh,
// so a gh that writes to it cannot put a line User into the status stream and fail
// the check. Control: the same fake printing User on stdout does fail it.
func TestCheck_R28_LoginCall_GHCannotWriteToTheStatusDescriptor(t *testing.T) {
	c := newCheckFx(t)
	c.setCheckGH("echo "+checkExpected, "{ echo User >&4; } 2>/dev/null; echo Bot")
	if res := c.check(); res.exit != 0 {
		t.Fatalf("exit = %d, want 0 (gh's write to fd 4 must go nowhere); stderr=%q", res.exit, res.stderr)
	}
	c = newCheckFx(t)
	c.setCheckGH("echo "+checkExpected, "echo User")
	expectCheck(t, c.check(), 1, "login-check")
}

// R-28 login-check: a fake gh printing User on the login call exits 1 naming
// login-check, with both earlier checks passed (the canary ran first).
func TestCheck_R28_LoginPrintsUser_ExitsOneLoginCheck(t *testing.T) {
	for name, user := range map[string]string{
		"User alone":        "echo User",
		"User among lines":  "echo Bot; echo User; echo Bot",
		"User, no newline":  "printf User",
		"User, non-zero rc": "echo User; exit 1",
	} {
		t.Run(name, func(t *testing.T) {
			c := newCheckFx(t)
			c.setCheckGH("echo "+checkExpected, user)
			res := c.check()
			expectCheck(t, res, 1, "login-check")
			if n := c.ghRuns(); n != 2 {
				t.Errorf("gh ran %d time(s), want 2 (canary passed, then login)", n)
			}
		})
	}
}

// R-28 login-check: it is a negative check. Output that is not the line User
// passes, a failing call included (a token that cannot see /user is the expected
// case).
func TestCheck_R28_LoginDoesNotPrintUser_Passes(t *testing.T) {
	for name, user := range map[string]string{
		"Bot":                 "echo Bot",
		"Organization":        "echo Organization",
		"Users":               "echo Users",
		"UserX":               "echo UserX",
		"lowercase user":      "echo user",
		"nothing and failing": "exit 1",
		"an error body":       "echo '{\"message\":\"Resource not accessible by integration\"}'; exit 1",
	} {
		t.Run(name, func(t *testing.T) {
			c := newCheckFx(t)
			c.setCheckGH("echo "+checkExpected, user)
			if res := c.check(); res.exit != 0 {
				t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
			}
		})
	}
}

// R-28: the command's stdout and stderr hold no token, in every exit class. The
// control follows: a copy of the command that also prints the token, on stdout or
// on stderr, makes the same scan fail.
func TestCheck_R28_OutputHoldsNoToken_AndTheSeededControlTrips(t *testing.T) {
	scenarios := []struct {
		name string
		exit int
		set  func(t *testing.T, c *checkFx)
	}{
		{"pass", 0, func(t *testing.T, c *checkFx) {}},
		{"byte-compare", 1, func(t *testing.T, c *checkFx) {
			if err := os.WriteFile(c.deployed, []byte(shimTrackedText(t)+"#\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"pin-canary", 1, func(t *testing.T, c *checkFx) { c.setCheckGH("echo otherowner/otherrepo", "echo Bot") }},
		{"login-check", 1, func(t *testing.T, c *checkFx) { c.setCheckGH("echo "+checkExpected, "echo User") }},
		{"preconditions", 2, func(t *testing.T, c *checkFx) { c.callDir = c.root }},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			c := newCheckFx(t)
			s.set(t, c)
			res := c.check()
			if res.exit != s.exit {
				t.Fatalf("exit = %d, want %d; stderr=%q", res.exit, s.exit, res.stderr)
			}
			if strings.Contains(res.stdout+res.stderr, c.token) {
				t.Errorf("the command's output holds the token")
			}
		})
	}
	const passLine = "command printf 'check-gh-shim: pass\\n'\n"
	seeds := map[string]string{
		"stdout": passLine + "sigil-helper token --landing \"$_sck_expected\"\n",
		"stderr": passLine + "sigil-helper token --landing \"$_sck_expected\" >&2\n",
	}
	for name, seeded := range seeds {
		t.Run("control/"+name, func(t *testing.T) {
			c := newCheckFx(t)
			dir := filepath.Join(c.fx, "copies", "cmd-"+name)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			text := shimEdit(t, mustRead(t, checkTrackedPath(t)), [2]string{passLine, seeded})
			cp := filepath.Join(dir, "check-gh-shim")
			if err := os.WriteFile(cp, []byte(text), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(shimTrackedText(t)), 0o755); err != nil {
				t.Fatal(err)
			}
			// The reference beside the copy must be committed text.
			shimGitRun(t, dir, "init", "-q")
			shimGitRun(t, dir, "add", "gh")
			shimGitRun(t, dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "fixture")
			res := c.runCmd(cp, checkExpected, c.other)
			if res.exit != 0 {
				t.Fatalf("seeded copy: exit = %d, want 0; stderr=%q", res.exit, res.stderr)
			}
			if !strings.Contains(res.stdout+res.stderr, c.token) {
				t.Errorf("the control did not trip: the seeded copy's output does not hold the token, so the scan above could not have seen a leak")
			}
		})
	}
}

// Hardening, following the shim's: the first line is exactly #!/bin/sh, tracing
// and allexport are cleared first, and a function named command is unset second.
func TestCheck_Hardening_FirstStatementsAndShebang(t *testing.T) {
	lines := strings.Split(mustRead(t, checkTrackedPath(t)), "\n")
	if len(lines) < 3 || lines[0] != "#!/bin/sh" || lines[1] != "set +x +v +a" {
		t.Fatalf("first lines = %q, want #!/bin/sh then set +x +v +a", lines[:min(2, len(lines))])
	}
	next := ""
	for _, l := range lines[2:] {
		if s := strings.TrimSpace(l); s != "" && !strings.HasPrefix(s, "#") {
			next = s
			break
		}
	}
	if next != "unset -f command" {
		t.Errorf("third statement = %q, want unset -f command", next)
	}
}

// The command's name scan is wider than the shim's: names of either case, and
// `for` loop variables. The shim's own scan (shimAssignedNameRe) is lower-case only
// because the shim deliberately assigns upper-case names: IFS (twice, in its
// git_clean and its gh-real-path read), the GODEBUG and SIGIL_GITHUB_API_URL
// restores, and the four hand-off names on its final `exec gh` line. Widening that
// scan needs an exemption list there; that is follow-up task #5013, with the shim's
// own fixes.
var (
	checkAssignedNameRe = regexp.MustCompile(`(?:^|[\s;|&(])([A-Za-z_][A-Za-z0-9_]*)=`)
	checkForNameRe      = regexp.MustCompile(`\bfor ([A-Za-z_][A-Za-z0-9_]*) in\b`)
)

// checkUnprefixedAssignments returns the names, of either case, the script assigns
// or binds as a loop variable without the private prefix, found with the anchor
// class (line start, whitespace, `;`, `|`, `&`, `(`), so an assignment inside a
// case arm or after a `;` is seen. Comment lines are skipped; an awk `-v name=` is
// awk's own variable; IFS, in the clean-git subshell, is the one exempt name.
func checkUnprefixedAssignments(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		var found []string
		for _, m := range checkAssignedNameRe.FindAllStringSubmatch(line, -1) {
			found = append(found, m[1])
		}
		for _, m := range checkForNameRe.FindAllStringSubmatch(line, -1) {
			found = append(found, m[1])
		}
		for _, n := range found {
			if strings.HasPrefix(n, "_sck_") || n == "IFS" || strings.Contains(line, "-v "+n+"=") {
				continue
			}
			out = append(out, n)
		}
	}
	return out
}

// The scan sees an unprefixed assignment wherever the shell allows one: at line
// start, after `;`, inside a case arm. The seeds are the control for the scan above.
func TestCheck_Hardening_UnprefixedAssignmentScanSeesCaseArmsAndSemicolons(t *testing.T) {
	for name, seed := range map[string]string{
		"line start":       "foo=1\n",
		"case arm":         "case $x in\n  a) foo=1 ;;\nesac\n",
		"case arm, inline": "case $x in a) foo=1 ;; esac\n",
		"after semicolon":  "true; foo=1\n",
		"after pipe":       "true | foo=1\n",
		"in a subshell":    "(foo=1)\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := checkUnprefixedAssignments(seed); len(got) != 1 || got[0] != "foo" {
				t.Errorf("scan of %q = %q, want [foo]", seed, got)
			}
		})
	}
	for name, seed := range map[string]struct{ text, want string }{
		"upper-case assignment":         {"GH_TOKEN=x\n", "GH_TOKEN"},
		"mixed-case assignment":         {"Foo=1\n", "Foo"},
		"upper-case, inside a case arm": {"case $x in a) PATH=1 ;; esac\n", "PATH"},
		"for loop variable":             {"for x in a b; do :; done\n", "x"},
		"for loop variable, upper-case": {"for X in a b; do :; done\n", "X"},
		"for loop variable, mid-line":   {"true; for x in a; do :; done\n", "x"},
	} {
		t.Run("flags/"+name, func(t *testing.T) {
			if got := checkUnprefixedAssignments(seed.text); len(got) != 1 || got[0] != seed.want {
				t.Errorf("scan of %q = %q, want [%s]", seed.text, got, seed.want)
			}
		})
	}
	for name, ok := range map[string]string{
		"prefixed":       "_sck_x=1\ncase $x in a) _sck_y=2 ;; esac\n",
		"comment":        "# foo=1\n",
		"awk -v":         "awk -v r=\"$_sck_x\" '{}'\n",
		"upper-case IFS": "IFS=x\n",
		"prefixed for":   "for _sck_x in a b; do :; done\n",
	} {
		t.Run("clean/"+name, func(t *testing.T) {
			if got := checkUnprefixedAssignments(ok); len(got) != 0 {
				t.Errorf("scan of %q = %q, want none", ok, got)
			}
		})
	}
}

// checkUnsetLine returns the script's `unset _sck_...` line and the names on it.
func checkUnsetLine(text string) (string, map[string]bool) {
	var line string
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "unset _sck_") {
			line = l
		}
	}
	listed := map[string]bool{}
	if line != "" {
		for _, n := range strings.Fields(line)[1:] {
			listed[n] = true
		}
	}
	return line, listed
}

var checkUsedNameRe = regexp.MustCompile(`_sck_[A-Za-z0-9_]+`)

// checkUnlistedNames returns every _sck_ name the text uses that is not in listed.
func checkUnlistedNames(text string, listed map[string]bool) []string {
	var out []string
	for _, n := range checkUsedNameRe.FindAllString(text, -1) {
		if !listed[n] {
			out = append(out, n)
		}
	}
	return out
}

// The used-name scan must see a name of either case that is not on the unset line,
// and must not flag one that is.
func TestCheck_Hardening_UnsetLineScanSeesNamesOfEitherCase(t *testing.T) {
	for name, seed := range map[string]struct{ text, want string }{
		"lower-case name missing":              {"unset _sck_a\n_sck_a=1\n_sck_b=2\n", "_sck_b"},
		"upper-case first letter missing":      {"unset _sck_a\n_sck_Tmp=x\n", "_sck_Tmp"},
		"upper-case after a listed lower name": {"unset _sck_a\n_sck_aB=x\n", "_sck_aB"},
	} {
		t.Run("flags/"+name, func(t *testing.T) {
			_, listed := checkUnsetLine(seed.text)
			got := checkUnlistedNames(seed.text, listed)
			if len(got) != 1 || got[0] != seed.want {
				t.Errorf("unlisted names of %q = %q, want [%s]", seed.text, got, seed.want)
			}
		})
	}
	t.Run("clean", func(t *testing.T) {
		text := "unset _sck_a _sck_B\n_sck_a=1\n_sck_B=2\n"
		_, listed := checkUnsetLine(text)
		if got := checkUnlistedNames(text, listed); len(got) != 0 {
			t.Errorf("unlisted names of %q = %q, want none", text, got)
		}
	})
}

// Hardening: every variable the command assigns carries the private prefix and is
// unset before first use, so a caller-exported name never reaches gh. The lexical
// half reads the script; the behavioural half exports every listed name from the
// caller and finds none in the environment of the gh the shim starts.
func TestCheck_Hardening_InternalNamesAreNotExportedToGH(t *testing.T) {
	text := mustRead(t, checkTrackedPath(t))
	unsetLine, listed := checkUnsetLine(text)
	if unsetLine == "" {
		t.Fatalf("no `unset _sck_...` line in the command")
	}
	for _, n := range checkUnlistedNames(text, listed) {
		t.Errorf("%s is used but missing from the unset line", n)
	}
	for _, n := range checkUnprefixedAssignments(text) {
		t.Errorf("assignment to %q does not carry the _sck_ prefix", n)
	}
	c := newCheckFx(t)
	for n := range listed {
		c.setEnv(n, "leak")
	}
	res := c.check()
	if res.exit != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%q", res.exit, res.stderr)
	}
	env := c.ghEnv()
	for n := range listed {
		if v, ok := env[n]; ok {
			t.Errorf("gh inherited %s=%q from the caller", n, v)
		}
	}
}
