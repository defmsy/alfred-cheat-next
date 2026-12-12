package changelog

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// repo is a throw-away git repository for a test.
type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	r := repo{t: t, dir: t.TempDir()}
	r.git("init", "--quiet", "--initial-branch=main")
	return r
}

func (r repo) git(args ...string) {
	r.t.Helper()
	identity := []string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}
	cmd := exec.Command("git", append(identity, args...)...) //nolint:gosec // G204: test helper with fixed arguments.
	cmd.Dir = r.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func (r repo) commit(subject string) {
	r.t.Helper()
	r.git("commit", "--quiet", "--allow-empty", "-m", subject)
}

func subjects(commits []Commit) []string {
	var got []string
	for _, c := range commits {
		got = append(got, c.Subject)
	}
	return got
}

func TestForTagFirstRelease(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: one")
	r.commit("fix: two")
	r.git("tag", "-a", "v0.1.0", "-m", "v0.1.0")
	r.commit("feat: after the tag")

	commits, previous, err := ForTag(r.dir, "v0.1.0")

	if err != nil {
		t.Fatal(err)
	}
	if previous != "" {
		t.Errorf("previous = %q, want none", previous)
	}
	if want := []string{"feat: one", "fix: two"}; !reflect.DeepEqual(subjects(commits), want) {
		t.Errorf("subjects = %q, want %q (oldest first, nothing after the tag)", subjects(commits), want)
	}
	if commits[0].Hash == "" {
		t.Error("commits must carry a short hash")
	}
}

func TestForTagLaterRelease(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: one")
	r.git("tag", "v0.1.0")
	r.commit("fix: two")
	r.commit("docs: three")
	r.git("tag", "v0.1.1")
	r.commit("feat: four")
	r.git("tag", "v0.2.0")

	commits, previous, err := ForTag(r.dir, "v0.1.1")

	if err != nil {
		t.Fatal(err)
	}
	if previous != "v0.1.0" {
		t.Errorf("previous = %q, want v0.1.0", previous)
	}
	if want := []string{"fix: two", "docs: three"}; !reflect.DeepEqual(subjects(commits), want) {
		t.Errorf("subjects = %q, want %q", subjects(commits), want)
	}
}

func TestForTagOrdersVersionsNumerically(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: one")
	r.git("tag", "v0.2.0")
	r.commit("feat: two")
	r.git("tag", "v0.10.0")
	r.commit("feat: three")
	r.git("tag", "v0.11.0")

	_, previous, err := ForTag(r.dir, "v0.11.0")

	if err != nil {
		t.Fatal(err)
	}
	if previous != "v0.10.0" {
		t.Errorf("previous = %q, want v0.10.0 (not v0.2.0)", previous)
	}
}

func TestForTagIgnoresOtherTags(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: one")
	r.git("tag", "v0.1.0")
	r.git("tag", "v0.1.0-rc.1")
	r.git("tag", "nightly")
	r.commit("fix: two")
	r.git("tag", "v0.1.1")

	_, previous, err := ForTag(r.dir, "v0.1.1")

	if err != nil {
		t.Fatal(err)
	}
	if previous != "v0.1.0" {
		t.Errorf("previous = %q, want v0.1.0", previous)
	}
}

func TestForTagSkipsMergeCommits(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: base")
	r.git("tag", "v0.1.0")
	r.git("checkout", "--quiet", "-b", "side")
	r.commit("fix: on the side")
	r.git("checkout", "--quiet", "main")
	r.commit("feat: on main")
	r.git("merge", "--quiet", "--no-ff", "-m", "Merge branch side", "side")
	r.git("tag", "v0.2.0")

	commits, _, err := ForTag(r.dir, "v0.2.0")

	if err != nil {
		t.Fatal(err)
	}
	for _, subject := range subjects(commits) {
		if strings.HasPrefix(subject, "Merge") {
			t.Errorf("merge commit %q must be left out", subject)
		}
	}
	if len(commits) != 2 {
		t.Errorf("got %q, want the two real commits", subjects(commits))
	}
}

func TestForTagRejectsOtherNames(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: one")
	for _, name := range []string{"main", "v1", "v1.2.3-rc.1", "--all", "v1.2.3 --all", ""} {
		if _, _, err := ForTag(r.dir, name); err == nil {
			t.Errorf("ForTag(%q) must fail", name)
		}
	}
}

func TestForTagFailsForAMissingTag(t *testing.T) {
	r := newRepo(t)
	r.commit("feat: one")

	if _, _, err := ForTag(r.dir, "v9.9.9"); err == nil {
		t.Error("want an error for a tag that does not exist")
	}
}

func TestForTagFailsOutsideARepository(t *testing.T) {
	if _, _, err := ForTag(t.TempDir(), "v0.1.0"); err == nil {
		t.Error("want an error outside a git repository")
	}
}
