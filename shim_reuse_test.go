package main_test

// Tests of the stored landing token (R-16): when it is reused, when it is not,
// how it is written, and what a path that cannot be used does to the call. The
// load is a check on a credential boundary, so each of its conditions is broken
// one at a time against the same well-formed file that is reused, and each has a
// copy of the shim without that condition which then accepts the broken file.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	shimStorePrefix = "gh shim: store:"
	// The fixed clock of these tests, in seconds since the epoch.
	shimNow      = 1900000000
	shimOwnRepo  = "fixowner/fixrepo"
	shimReuseFor = 3000
)

func (f *shimFixture) storedDir() string {
	return filepath.Join(f.home, ".cache", "sigil", "gh-shim")
}

// storedPath is spelled from R-16, not from the script.
func (f *shimFixture) storedPath(repo string) string {
	return filepath.Join(f.storedDir(), strings.Replace(repo, "/", "+", 1))
}

// dropStored removes the fixture repository's stored token so that the next call
// mints. It fails when there is nothing to remove: a test that reseeds this way
// relies on the call before it having stored one.
func (f *shimFixture) dropStored() {
	f.t.Helper()
	if err := os.Remove(f.storedPath(shimOwnRepo)); err != nil {
		f.t.Fatalf("remove the stored token: %v", err)
	}
}

func (f *shimFixture) seedStored(repo, content string) string {
	f.t.Helper()
	if err := os.MkdirAll(f.storedDir(), 0o700); err != nil {
		f.t.Fatal(err)
	}
	p := f.storedPath(repo)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
	return p
}

func shimStoredLine(at int, repo, token string) string {
	return fmt.Sprintf("%d\t%s\t%s\n", at, repo, token)
}

// fixEpoch makes every `+%s` reading print now; other questions reach the real date.
func (f *shimFixture) fixEpoch(now int) {
	f.t.Helper()
	shimWriteExec(f.t, filepath.Join(f.bin, "date"),
		"[ \"$1\" = '+%s' ] && { echo "+strconv.Itoa(now)+"; exit 0; }\nexec '"+shimMustLook(f.t, "date")+"' \"$@\"\n")
}

// seqHelper makes each helper run print the fixture token with the run's number.
func (f *shimFixture) seqHelper() {
	f.t.Helper()
	seq := filepath.Join(f.fx, "seq")
	f.setHelper("n=0\n[ -f '" + seq + "' ] && read n < '" + seq + "'\nn=$((n+1))\necho $n > '" + seq + "'\nprintf '%s\\n' " + f.token + "-$n")
}

func (f *shimFixture) mustRun(args ...string) shimResult {
	f.t.Helper()
	if len(args) == 0 {
		args = []string{"api", "user"}
	}
	res := f.run(args...)
	if res.exit != 0 {
		f.t.Fatalf("exit %d, stderr=%q", res.exit, res.stderr)
	}
	return res
}

func (f *shimFixture) outcomes() []string {
	var out []string
	for _, r := range f.records() {
		out = append(out, r.outcome)
	}
	return out
}

// R-16: two consecutive calls run the helper once and hand gh the same token.
func TestShim_R16_SecondCallReusesTheStoredToken(t *testing.T) {
	f := newShimFixture(t)
	f.seqHelper()
	f.mustRun()
	first := f.ghEnv()["GH_TOKEN"]
	res := f.mustRun()
	second := f.ghEnv()["GH_TOKEN"]
	if n := len(f.helperCalls()); n != 1 {
		t.Errorf("the helper should run once, ran %d times", n)
	}
	if first != f.token+"-1" || second != first {
		t.Errorf("both calls should get the first token, got %q and %q", first, second)
	}
	if res.stderr != "" {
		t.Errorf("a reusing call prints nothing, got %q", res.stderr)
	}
	recs := f.records()
	if len(recs) != 2 || recs[0].outcome != "minted" || recs[1].outcome != "reused" {
		t.Fatalf("record outcomes = %q, want minted then reused", f.outcomes())
	}
	if recs[1].class != "narrowed" || recs[1].mintSeconds != "" || recs[1].repo != shimOwnRepo {
		t.Errorf("reused line should be narrowed with no mint_seconds: %q", recs[1].raw)
	}
	fields := strings.Split(strings.TrimSuffix(mustRead(t, f.storedPath(shimOwnRepo)), "\n"), "\t")
	if len(fields) != 3 || fields[1] != shimOwnRepo || fields[2] != f.token+"-1" {
		t.Errorf("stored file fields = %q", fields)
	}
	if at, err := strconv.ParseInt(fields[0], 10, 64); err != nil || time.Since(time.Unix(at, 0)) > 2*time.Minute {
		t.Errorf("minted_at = %q, want the current epoch seconds (%v)", fields[0], err)
	}
}

// R-16: reused at 2,999 seconds old; minted at 3,000 and at one second ahead of
// the clock, and the file then holds the new token.
func TestShim_R16_AgeBoundaries(t *testing.T) {
	for _, c := range []struct {
		name  string
		at    int
		reuse bool
	}{
		{"2999 seconds old", shimNow - (shimReuseFor - 1), true},
		{"the clock's own second", shimNow, true},
		{"3000 seconds old", shimNow - shimReuseFor, false},
		{"one second after the clock", shimNow + 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newShimFixture(t)
			f.fixEpoch(shimNow)
			stored := "stored" + shimRandomToken(t)
			p := f.seedStored(shimOwnRepo, shimStoredLine(c.at, shimOwnRepo, stored))
			f.mustRun()
			want, calls := f.token, 1
			if c.reuse {
				want, calls = stored, 0
			}
			if got := f.ghEnv()["GH_TOKEN"]; got != want {
				t.Errorf("GH_TOKEN = %q, want %q", got, want)
			}
			if n := len(f.helperCalls()); n != calls {
				t.Errorf("helper ran %d times, want %d", n, calls)
			}
			if !c.reuse {
				if got := mustRead(t, p); got != shimStoredLine(shimNow, shimOwnRepo, f.token) {
					t.Errorf("the file should hold the new token, got %q", got)
				}
			}
		})
	}
}

// shimBadStored is one file that must not load: the usable file changed in one
// respect. mode, when set, is applied after writing. drop names the shim text
// whose removal or change makes a copy accept the file again ("" where no single
// condition guards it).
type shimBadStored struct {
	name    string
	content func(stored string) string
	mode    os.FileMode
	drop    [2]string
}

const (
	shimLoadRepoCond  = `if (f[2] "" != repo "") exit 1`
	shimLoadFieldCond = `if (NR != 1 || split(line, f, "\t") != 3) exit 1`
	shimLoadDigitCond = `if (f[1] !~ /^[123456789][0123456789]*$/) exit 1`
	shimLoadTokenCond = `if (f[3] == "" || f[3] ~ /[ \r]/) exit 1`
)

func shimBadStoredFiles() []shimBadStored {
	at := shimNow - 60
	line := func(fields ...string) string { return strings.Join(fields, "\t") + "\n" }
	good := strconv.Itoa(at)
	noRepo := [2]string{shimLoadRepoCond, ""}
	noCount := [2]string{shimLoadFieldCond, `split(line, f, "\t")`}
	noDigit := [2]string{shimLoadDigitCond, ""}
	noToken := [2]string{shimLoadTokenCond, ""}
	return []shimBadStored{
		{"another repository", func(s string) string { return line(good, "other/x", s) }, 0, noRepo},
		{"the same repository in another letter case", func(s string) string { return line(good, "FixOwner/FixRepo", s) }, 0, noRepo},
		{"two lines", func(s string) string { return line(good, shimOwnRepo, s) + line(good, shimOwnRepo, s) }, 0, noCount},
		{"a second, empty line", func(s string) string { return line(good, shimOwnRepo, s) + "\n" }, 0, noCount},
		{"two fields", func(s string) string { return line(good, shimOwnRepo) }, 0, [2]string{}},
		{"four fields", func(s string) string { return line(good, shimOwnRepo, s, "extra") }, 0, noCount},
		// A valid-looking time with a letter: a bare word would read as zero,
		// expired, on a shim with no digit check.
		{"a time that is not digits", func(s string) string { return line(good+"x", shimOwnRepo, s) }, 0, noDigit},
		{"a time with a leading zero", func(s string) string { return line("0"+good, shimOwnRepo, s) }, 0, noDigit},
		{"a time of 30 digits", func(s string) string { return line(strings.Repeat("1", 30), shimOwnRepo, s) }, 0, [2]string{}},
		{"an empty token", func(s string) string { return line(good, shimOwnRepo, "") }, 0, noToken},
		{"a token holding a space", func(s string) string { return line(good, shimOwnRepo, s+" x") }, 0, noToken},
		{"a token holding a carriage return", func(s string) string { return line(good, shimOwnRepo, s+"\r") }, 0, noToken},
		{"an empty file", func(s string) string { return "" }, 0, [2]string{}},
		{"a file that cannot be read", func(s string) string { return line(good, shimOwnRepo, s) }, 0o200, [2]string{}},
	}
}

func (f *shimFixture) seedBad(b shimBadStored, stored string) string {
	f.t.Helper()
	p := f.seedStored(shimOwnRepo, b.content(stored))
	if b.mode != 0 {
		if os.Geteuid() == 0 {
			f.t.Fatalf("an unreadable file cannot be made as root")
		}
		if err := os.Chmod(p, b.mode); err != nil {
			f.t.Fatal(err)
		}
	}
	return p
}

// R-16: the well-formed file is reused (the control); each change to it in one
// respect mints, prints nothing and never reaches gh; with a failing helper gh
// does not start and the record shows mint-failed.
func TestShim_R16_AFileThatDoesNotLoadIsNeverUsed(t *testing.T) {
	t.Run("control: the well-formed file is reused", func(t *testing.T) {
		f := newShimFixture(t)
		f.fixEpoch(shimNow)
		f.seedStored(shimOwnRepo, shimStoredLine(shimNow-60, shimOwnRepo, "stored-ok"))
		res := f.mustRun()
		if f.ghEnv()["GH_TOKEN"] != "stored-ok" || len(f.helperCalls()) != 0 || res.stderr != "" {
			t.Errorf("want the stored token, no mint and no output; got %q, %d mint(s), %q", f.ghEnv()["GH_TOKEN"], len(f.helperCalls()), res.stderr)
		}
	})
	for _, b := range shimBadStoredFiles() {
		t.Run(b.name+": mints", func(t *testing.T) {
			f := newShimFixture(t)
			f.fixEpoch(shimNow)
			stored := "stored" + shimRandomToken(t)
			f.seedBad(b, stored)
			res := f.mustRun()
			if res.stderr != "" {
				t.Errorf("stderr should be empty, got %q", res.stderr)
			}
			if got := f.ghEnv()["GH_TOKEN"]; got != f.token {
				t.Errorf("GH_TOKEN = %q, want the minted token", got)
			}
			if names := shimNamesHolding(f.ghEnv(), stored); len(names) != 0 {
				t.Errorf("the seeded value is in gh's environment under %q", names)
			}
			if n := len(f.helperCalls()); n != 1 {
				t.Errorf("helper ran %d times, want 1", n)
			}
		})
		t.Run(b.name+": no fallback when the mint fails", func(t *testing.T) {
			f := newShimFixture(t)
			f.fixEpoch(shimNow)
			stored := "stored" + shimRandomToken(t)
			f.seedBad(b, stored)
			f.setHelper("exit 1")
			res := f.run("api", "user")
			f.expectRefused(res, "mint-failed")
			f.expectOneRecord("mint-failed", shimOwnRepo)
			if strings.Contains(res.stdout+res.stderr, stored) {
				t.Errorf("the seeded token is in the output")
			}
		})
		if b.drop[0] == "" {
			continue
		}
		t.Run(b.name+": control, a copy without the condition takes the file", func(t *testing.T) {
			f := newShimFixture(t)
			f.fixEpoch(shimNow)
			stored := "stored" + shimRandomToken(t)
			f.seedBad(b, stored)
			f.shim = f.editedCopy("no-condition", b.drop)
			res := f.run("api", "user")
			if n := len(f.helperCalls()); n != 0 {
				t.Errorf("the copy should accept the file and not mint, helper ran %d times", n)
			}
			// A bad token that gets past the load still meets the shim's check on
			// every token, so there the copy refuses the call instead.
			if b.drop[0] == shimLoadTokenCond {
				f.expectRefused(res, "mint-failed")
			} else if res.exit != 0 || f.ghEnv()["GH_TOKEN"] != stored {
				t.Errorf("the copy should hand gh the file's token: exit %d, GH_TOKEN %q", res.exit, f.ghEnv()["GH_TOKEN"])
			}
		})
	}
	for name, c := range map[string]struct {
		at   int
		edit [2]string
	}{
		"an expired file":              {shimNow - shimReuseFor, [2]string{"now - f[1] >= 3000", "0"}},
		"a file dated after the clock": {shimNow + 1, [2]string{"f[1] + 0 > now + 0 ||", ""}},
	} {
		t.Run(name+": no fallback, and the control copy takes it", func(t *testing.T) {
			f := newShimFixture(t)
			f.fixEpoch(shimNow)
			f.seedStored(shimOwnRepo, shimStoredLine(c.at, shimOwnRepo, "stored-old"))
			f.setHelper("exit 1")
			f.expectRefused(f.run("api", "user"), "mint-failed")
			f.shim = f.editedCopy("no-age", c.edit)
			f.mustRun()
			if got := f.ghEnv()["GH_TOKEN"]; got != "stored-old" {
				t.Errorf("the copy without the condition should hand over the file's token, got %q", got)
			}
		})
	}
}

// shimUnusable builds, at the stored-token path, a thing that is not a regular
// file, and returns the link target when there is one.
func shimUnusable() []nonRegularKind {
	usable := func(t *testing.T, path, dir string) string {
		target := filepath.Join(dir, "linked-token")
		if err := os.WriteFile(target, []byte(shimStoredLine(shimNow-60, shimOwnRepo, "stored-linked")), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		return target
	}
	all := shimNonRegularKinds()
	return []nonRegularKind{all[0], all[3], all[4], {"a symlink to a usable file", usable}}
}

func shimDescribePath(t *testing.T, p string) string {
	t.Helper()
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatalf("the path is gone: %v", err)
	}
	s := fi.Mode().String()
	if fi.Mode()&os.ModeSymlink != 0 {
		dst, err := os.Readlink(p)
		if err != nil {
			t.Fatal(err)
		}
		s += " -> " + dst
	}
	if fi.IsDir() {
		entries, err := os.ReadDir(p)
		if err != nil {
			t.Fatal(err)
		}
		s += " entries " + strconv.Itoa(len(entries))
	}
	return s
}

// R-16: a path that is not a regular file is neither read nor replaced. The call
// mints without blocking, prints one store line and leaves no file holding the
// token; with a failing helper gh does not start.
func TestShim_R16_APathThatIsNotARegularFileIsLeftAlone(t *testing.T) {
	for _, kind := range shimUnusable() {
		t.Run(kind.name, func(t *testing.T) {
			f := newShimFixture(t)
			f.fixEpoch(shimNow)
			if err := os.MkdirAll(f.storedDir(), 0o700); err != nil {
				t.Fatal(err)
			}
			p := f.storedPath(shimOwnRepo)
			target := kind.build(t, p, f.fx)
			var targetBefore string
			if target != "" {
				targetBefore = mustRead(t, target)
			}
			before := shimDescribePath(t, p)
			res, hung := f.runWithin(10*time.Second, "api", "user")
			if hung {
				t.Fatalf("the shim hung on the stored-token path; stderr=%q", res.stderr)
			}
			if res.exit != 0 || f.ghEnv()["GH_TOKEN"] != f.token {
				t.Fatalf("gh should start with the minted token: exit %d token %q stderr=%q", res.exit, f.ghEnv()["GH_TOKEN"], res.stderr)
			}
			if lines := shimLinesWith(res.stderr, shimStorePrefix); len(lines) != 1 {
				t.Errorf("expected one %q line, got %q", shimStorePrefix, res.stderr)
			}
			if strings.Contains(res.stdout+res.stderr, f.token) {
				t.Errorf("the token is in the shim's output")
			}
			if after := shimDescribePath(t, p); after != before {
				t.Errorf("the path changed from %q to %q", before, after)
			}
			if target != "" && mustRead(t, target) != targetBefore {
				t.Errorf("the link's target changed")
			}
			if hits := shimScanTree(t, f.root, f.token); len(hits) != 0 {
				t.Errorf("the minted token was left in %q", hits)
			}

			g := newShimFixture(t)
			g.fixEpoch(shimNow)
			if err := os.MkdirAll(g.storedDir(), 0o700); err != nil {
				t.Fatal(err)
			}
			kind.build(t, g.storedPath(shimOwnRepo), g.fx)
			g.setHelper("exit 1")
			res2, hung := g.runWithin(10*time.Second, "api", "user")
			if hung {
				t.Fatalf("the shim hung; stderr=%q", res2.stderr)
			}
			g.expectRefused(res2, "mint-failed")
			g.expectOneRecord("mint-failed", shimOwnRepo)
		})
	}
}

// R-14's shared seeded control, on the store line.
func TestShim_R16_SeededControl_TokenOnTheStoreLineIsCaught(t *testing.T) {
	f := newShimFixture(t)
	f.seedStored(shimOwnRepo, "x\n")
	if err := os.Remove(f.storedPath(shimOwnRepo)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f.storedPath(shimOwnRepo), 0o700); err != nil {
		t.Fatal(err)
	}
	f.shim = f.editedCopy("store-line-leak", [2]string{`'gh shim: store: `, `'gh shim: store: '"$` + shimTokenVar + `"'`})
	res := f.mustRun()
	if lines := shimLinesWith(res.stderr, shimStorePrefix); len(lines) != 1 || !strings.Contains(lines[0], f.token) {
		t.Errorf("the control copy should leak the token on the store line, got %q", lines)
	}
}

// The load succeeding is awk's exit status. An awk that exits 0 and prints
// nothing must not hand gh an empty token. Control: a copy whose check lets an
// empty token through does.
func TestShim_R16_ALoadThatPrintsNothingDoesNotStartGH(t *testing.T) {
	f := newShimFixture(t)
	f.seedStored(shimOwnRepo, "anything\n")
	shimWriteExec(t, filepath.Join(f.bin, "awk"), "case \"$*\" in *'NR == 1'*) exit 0 ;; esac\nexec '"+shimMustLook(t, "awk")+"' \"$@\"\n")
	f.expectRefused(f.run("api", "user"), "mint-failed")
	f.shim = f.editedCopy("empty-allowed", [2]string{`''|*" "*|`, `*" "*|`})
	f.mustRun()
	if got, ok := f.ghEnv()["GH_TOKEN"]; !ok || got != "" {
		t.Errorf("the control copy should hand gh an empty token, got %q", got)
	}
}

// R-16: two sessions in clones of two repositories each hand over their own
// repository's token.
func TestShim_R16_EachRepositoryHasItsOwnFile(t *testing.T) {
	f := newShimFixture(t)
	f.fixEpoch(shimNow)
	other := f.newClone("other", "https://github.com/other/x")
	f.seedStored(shimOwnRepo, shimStoredLine(shimNow-60, shimOwnRepo, "stored-a"))
	f.seedStored("other/x", shimStoredLine(shimNow-60, "other/x", "stored-b"))
	for _, c := range []struct{ dir, want string }{{f.clone, "stored-a"}, {other, "stored-b"}, {f.clone, "stored-a"}} {
		f.startHarness(c.dir)
		f.mustRun()
		if got := f.ghEnv()["GH_TOKEN"]; got != c.want {
			t.Errorf("a session in %s got %q, want %q", filepath.Base(c.dir), got, c.want)
		}
	}
	if n := len(f.helperCalls()); n != 0 {
		t.Errorf("both tokens were usable, helper ran %d times", n)
	}
}

// R-16, the comparison-removed control: a copy that does not compare the second
// field hands over another repository's token.
func TestShim_R16_SeededControl_WithoutTheRepositoryComparison(t *testing.T) {
	f := newShimFixture(t)
	f.fixEpoch(shimNow)
	f.seedStored(shimOwnRepo, shimStoredLine(shimNow-60, "other/x", "stored-other"))
	f.shim = f.editedCopy("no-repo-comparison", [2]string{shimLoadRepoCond, ""})
	f.mustRun()
	if got := f.ghEnv()["GH_TOKEN"]; got != "stored-other" {
		t.Errorf("the copy should hand over the other repository's token, got %q", got)
	}
}

// R-16: a failing mv leaves the call working, one store line, and no file
// holding the token.
func TestShim_R16_AFailingRenameLeavesNoTokenBehind(t *testing.T) {
	f := newShimFixture(t)
	ran := filepath.Join(f.fx, "mv.ran")
	shimWriteExec(t, filepath.Join(f.bin, "mv"), "echo run >> '"+ran+"'\necho 'mv: refused' >&2\nexit 1\n")
	res := f.mustRun()
	if len(shimReadLines(ran)) != 1 {
		t.Fatalf("the failing mv should run once, or this test reaches nothing; stderr=%q", res.stderr)
	}
	if lines := strings.Split(strings.TrimSuffix(res.stderr, "\n"), "\n"); len(lines) != 1 || !strings.HasPrefix(lines[0], shimStorePrefix) {
		t.Errorf("stderr should be one store line, got %q", res.stderr)
	}
	if got := f.ghEnv()["GH_TOKEN"]; got != f.token {
		t.Errorf("GH_TOKEN = %q, want the minted token", got)
	}
	if hits := shimScanTree(t, f.root, f.token); len(hits) != 0 {
		t.Errorf("the token was left in %q", hits)
	}
}

// runWithNoFileSpace runs the shim where every write to a file fails: SIGXFSZ
// ignored and a file size limit of zero. Its output is read through pipes.
func (f *shimFixture) runWithNoFileSpace(args ...string) shimResult {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", append([]string{"-c", `trap "" XFSZ; ulimit -f 0; exec "$0" "$@"`, f.shim}, args...)...)
	cmd.Dir = f.callDir
	cmd.Env = f.environ()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	res := shimResult{stdout: out.String(), stderr: errb.String()}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.exit = ee.ExitCode()
	} else if err != nil {
		f.t.Fatalf("run %s: %v", f.shim, err)
	}
	return res
}

// R-16, R-14: a store whose write fails, and a record whose write fails, put
// nothing on the call's own stdout. The fakes write no file.
func TestShim_R16_AFailedWriteReachesNeitherStream(t *testing.T) {
	newFixture := func(t *testing.T) *shimFixture {
		t.Helper()
		f := newShimFixture(t)
		shimWriteExec(t, filepath.Join(f.bin, "sigil-helper"), "printf '%s\\n' "+f.token+"\n")
		shimWriteExec(t, filepath.Join(f.fx, "gh-real"), "echo gh-output\n")
		return f
	}
	f := newFixture(t)
	res := f.runWithNoFileSpace("api", "user")
	if res.exit != 0 {
		t.Fatalf("exit %d, stderr=%q", res.exit, res.stderr)
	}
	// Exactly gh's own output: no token and no record line.
	if res.stdout != "gh-output\n" {
		t.Errorf("stdout should be gh's output alone, got %q", res.stdout)
	}
	if strings.Contains(res.stderr, f.token) {
		t.Errorf("the token reached stderr")
	}
	if n := len(shimLinesWith(res.stderr, shimStorePrefix)); n != 1 {
		t.Errorf("want one store line, got %d in %q", n, res.stderr)
	}
	if _, err := os.Lstat(f.storedPath(shimOwnRepo)); !os.IsNotExist(err) {
		t.Errorf("there should be no stored file (%v)", err)
	}
	if hits := shimScanTree(t, f.root, f.token); len(hits) != 0 {
		t.Errorf("the token was left in %q", hits)
	}

	t.Run("control, a failed write does not stop the store", func(t *testing.T) {
		g := newFixture(t)
		g.shim = g.editedCopy("store-unchained", [2]string{shimStoreTarget + " &&\n", shimStoreTarget + " ;\n"})
		g.runWithNoFileSpace("api", "user")
		if _, err := os.Lstat(g.storedPath(shimOwnRepo)); err != nil {
			t.Errorf("the control copy should leave a stored file: %v", err)
		}
	})
	// The two redirect controls are macOS runtime: other shells do not flush a
	// failed write's buffer to stdout, so there is no leak for them to show.
	t.Run("control, the store's subshell without its stdout redirect", func(t *testing.T) {
		if runtime.GOOS != "darwin" {
			t.Skip("macOS runtime control: the shell here does not leak")
		}
		g := newFixture(t)
		g.shim = g.editedCopy("store-stdout", [2]string{") >/dev/null 2>/dev/null; then", ") 2>/dev/null; then"})
		if c := g.runWithNoFileSpace("api", "user"); !strings.Contains(c.stdout, g.token) {
			t.Errorf("the control copy should print the token, so this test can see the leak; stdout=%q", c.stdout)
		}
	})
	t.Run("control, the record's subshell without its stdout redirect", func(t *testing.T) {
		if runtime.GOOS != "darwin" {
			t.Skip("macOS runtime control: the shell here does not leak")
		}
		g := newFixture(t)
		g.shim = g.editedCopy("record-stdout", [2]string{"  ) >/dev/null 2>/dev/null\n}", "  ) 2>/dev/null\n}"})
		if c := g.runWithNoFileSpace("api", "user"); !strings.Contains(c.stdout, shimOwnRepo) {
			t.Errorf("the control copy should print the record line, stdout=%q", c.stdout)
		}
	})
}

// R-16: a helper that prints a token and fails stores nothing.
func TestShim_R16_ARejectedMintIsNotStored(t *testing.T) {
	f := newShimFixture(t)
	f.setHelper("printf '%s\\n' " + f.token + "\nexit 1")
	f.expectRefused(f.run("api", "user"), "mint-failed")
	if hits := shimScanTree(t, f.root, f.token); len(hits) != 0 {
		t.Errorf("a rejected token was stored in %q", hits)
	}
}

// R-16: the stored time is the clock reading from before the helper started.
func TestShim_R16_StoredTimeIsTakenBeforeTheHelper(t *testing.T) {
	f := newShimFixture(t)
	clock := filepath.Join(f.fx, "clock")
	if err := os.WriteFile(clock, []byte(strconv.Itoa(shimNow)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	shimWriteExec(t, filepath.Join(f.bin, "date"),
		"[ \"$1\" = '+%s' ] && { read n < '"+clock+"'; echo \"$n\"; exit 0; }\nexec '"+shimMustLook(t, "date")+"' \"$@\"\n")
	f.setHelper("echo " + strconv.Itoa(shimNow+100) + " > '" + clock + "'\nprintf '%s\\n' " + f.token)
	f.mustRun()
	if got := mustRead(t, f.storedPath(shimOwnRepo)); got != shimStoredLine(shimNow, shimOwnRepo, f.token) {
		t.Errorf("stored file = %q, want the reading before the helper", got)
	}
}

func shimMode(t *testing.T, p string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

// R-16: the directory is 0700 after every call, the file 0600.
func TestShim_R16_ModesAreApplied(t *testing.T) {
	loosen := func(t *testing.T, f *shimFixture) {
		t.Helper()
		if err := os.Chmod(f.storedDir(), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f := newShimFixture(t)
	f.fixEpoch(shimNow)
	p := f.seedStored(shimOwnRepo, shimStoredLine(shimNow-shimReuseFor, shimOwnRepo, "stored-old"))
	if err := os.Chmod(p, 0o644); err != nil {
		t.Fatal(err)
	}
	loosen(t, f)
	f.mustRun()
	if d, m := shimMode(t, f.storedDir()), shimMode(t, p); d != 0o700 || m != 0o600 {
		t.Errorf("after a minting call: directory %v file %v, want 0700 and 0600", d, m)
	}
	loosen(t, f)
	f.mustRun()
	if n := len(f.helperCalls()); n != 1 {
		t.Fatalf("the second call should reuse, helper ran %d times", n)
	}
	if d := shimMode(t, f.storedDir()); d != 0o700 {
		t.Errorf("after a reusing call: directory %v, want 0700", d)
	}
}

// R-16: with the directory's path occupied the call mints, prints one store line
// and starts gh, and no file holds the token.
func TestShim_R16_AnOccupiedDirectoryPathStillMints(t *testing.T) {
	f := newShimFixture(t)
	if err := os.MkdirAll(filepath.Dir(f.storedDir()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.storedDir(), []byte("occupied"), 0o600); err != nil {
		t.Fatal(err)
	}
	res := f.mustRun()
	if lines := strings.Split(strings.TrimSuffix(res.stderr, "\n"), "\n"); len(lines) != 1 || !strings.HasPrefix(lines[0], shimStorePrefix) {
		t.Errorf("stderr should be one store line, got %q", res.stderr)
	}
	if got := f.ghEnv()["GH_TOKEN"]; got != f.token {
		t.Errorf("GH_TOKEN = %q, want the minted token", got)
	}
	if hits := shimScanTree(t, f.root, f.token); len(hits) != 0 {
		t.Errorf("the token was left in %q", hits)
	}
}

// setBarrierHelper installs a helper that holds each run until n have started,
// so no late call finds what an earlier one stored, then runs emit.
func (f *shimFixture) setBarrierHelper(n int, emit string) {
	f.t.Helper()
	barrier := filepath.Join(f.fx, "barrier")
	if err := os.Mkdir(barrier, 0o700); err != nil {
		f.t.Fatal(err)
	}
	f.setHelper(": > '" + barrier + "'/$$\ni=0\nwhile :; do\n  set -- '" + barrier + "'/*\n  [ $# -ge " + strconv.Itoa(n) +
		" ] && break\n  i=$((i+1))\n  [ $i -lt 600 ] || exit 1\n  '" + shimMustLook(f.t, "sleep") + "' 0.05\ndone\n" + emit)
}

// R-16: ten concurrent calls with nothing stored leave one well-formed file.
func TestShim_R16_ConcurrentCallsLeaveOneWellFormedFile(t *testing.T) {
	f := newShimFixture(t)
	f.fixEpoch(shimNow)
	const n = 10
	f.setBarrierHelper(n, "printf '%s\\n' "+f.token+"-$$")
	var wg sync.WaitGroup
	results := make([]shimResult, n)
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = f.runErr("api", "user")
		}()
	}
	wg.Wait()
	for i := range n {
		if errs[i] != nil || results[i].exit != 0 || results[i].stderr != "" {
			t.Fatalf("call %d: err=%v exit=%d stderr=%q", i, errs[i], results[i].exit, results[i].stderr)
		}
	}
	entries, err := os.ReadDir(f.storedDir())
	if err != nil || len(entries) != 1 {
		t.Fatalf("the directory should hold one file, got %v (%v)", entries, err)
	}
	fields := strings.Split(mustRead(t, f.storedPath(shimOwnRepo)), "\t")
	if len(fields) != 3 || fields[0] != strconv.Itoa(shimNow) || fields[1] != shimOwnRepo ||
		!strings.HasPrefix(fields[2], f.token+"-") || strings.Count(fields[2], "\n") != 1 {
		t.Errorf("stored file is not well formed: %q", fields)
	}
}

// R-16: sigil's own cache is neither changed nor read.
func TestShim_R16_SigilsOwnCacheIsUntouched(t *testing.T) {
	f := newShimFixture(t)
	dir := filepath.Join(f.home, ".cache", "sigil")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	full := "full" + shimRandomToken(t)
	entry := filepath.Join(dir, "12345.json")
	body := `{"token":"` + full + `","expiry":"2100-01-01T00:00:00Z"}`
	if err := os.WriteFile(entry, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		f.mustRun()
		if names := shimNamesHolding(f.ghEnv(), full); len(names) != 0 {
			t.Errorf("sigil's cached token reached gh under %q", names)
		}
		if names := shimNamesHolding(f.helperEnv(), full); len(names) != 0 {
			t.Errorf("sigil's cached token reached the helper under %q", names)
		}
	}
	if n := len(f.helperCalls()); n != 1 {
		t.Fatalf("the second call should reuse, helper ran %d times", n)
	}
	if got := mustRead(t, entry); got != body {
		t.Errorf("sigil's cache entry changed: %q", got)
	}
}
