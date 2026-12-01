package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// sandbox points cpm's state at a fresh temp dir and returns it.
func sandbox(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv(envProfile, "")
	return root
}

func TestWithin(t *testing.T) {
	j := filepath.Join
	base := filepath.Join(string(filepath.Separator), "dev", "own")
	if runtime.GOOS == "windows" {
		base = `D:\dev\own`
	}
	cases := []struct {
		p, root string
		want    bool
	}{
		{base, base, true},
		{j(base, "cpm"), base, true},
		{j(base, "cpm", "sub"), base, true},
		{base + "er", base, false}, // sibling sharing a prefix
		{filepath.Dir(base), base, false},
		{j(base, "cpm"), base + string(filepath.Separator), true},
		{j(base, "cpm"), filepath.VolumeName(base) + string(filepath.Separator), true},
	}
	if runtime.GOOS == "windows" {
		cases = append(cases,
			struct {
				p, root string
				want    bool
			}{`d:\DEV\own\cpm`, `D:\dev\own`, true},
			struct {
				p, root string
				want    bool
			}{`D:\dev\own\cpm`, `D:/dev/own`, true},
			struct {
				p, root string
				want    bool
			}{`C:\dev\own\cpm`, `D:\dev\own`, false},
		)
	}
	for _, c := range cases {
		if got := within(c.p, c.root); got != c.want {
			t.Errorf("within(%q, %q) = %v, want %v", c.p, c.root, got, c.want)
		}
	}
}

func TestAddResolveRemove(t *testing.T) {
	root := sandbox(t)
	cfg := filepath.Join(root, "claude-work")
	if err := run([]string{"add", "work", cfg}); err != nil {
		t.Fatal(err)
	}
	// The registry entry must be a plain pointer file, not a symlink, so it
	// works without Developer Mode on Windows.
	st, err := os.Lstat(profilePath("work"))
	if err != nil || !st.Mode().IsRegular() {
		t.Fatalf("profile entry: mode=%v err=%v, want regular file", st, err)
	}
	got, err := profileDir("work")
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.EvalSymlinks(cfg); got != want {
		t.Errorf("profileDir = %q, want %q", got, want)
	}

	proj := filepath.Join(root, "proj", "sub")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"add", "home", filepath.Join(root, "claude-home")}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"use", "work", "--dir", filepath.Join(root, "proj")}); err != nil {
		t.Fatal(err)
	}
	t.Chdir(proj)
	r, err := resolve()
	if err != nil {
		t.Fatal(err)
	}
	if r.name != "work" || !strings.HasPrefix(r.source, "rule ") {
		t.Errorf("resolve = %+v, want work from a dir rule", r)
	}
	t.Chdir(root)
	if err := run([]string{"use", "home", "--global"}); err != nil {
		t.Fatal(err)
	}
	if r, _ := resolve(); r.name != "home" || r.source != "default" {
		t.Errorf("outside the rule: resolve = %+v, want home (default)", r)
	}

	if err := run([]string{"rm", "work"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cfg); err != nil {
		t.Errorf("rm must leave the config dir alone: %v", err)
	}
}

func TestRemoveRefusesRealDir(t *testing.T) {
	sandbox(t)
	if err := run([]string{"add", "inplace"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"rm", "inplace"}); err == nil {
		t.Fatal("rm of a real directory profile should fail")
	}
}

func TestLegacySymlinkProfile(t *testing.T) {
	root := sandbox(t)
	cfg := filepath.Join(root, "legacy")
	if err := os.MkdirAll(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(profilesDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cfg, profilePath("legacy")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	got, err := profileDir("legacy")
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.EvalSymlinks(cfg); got != want {
		t.Errorf("profileDir = %q, want %q", got, want)
	}
	if err := run([]string{"rm", "legacy"}); err != nil {
		t.Fatal(err)
	}
}

func TestPinDirReplacesSamePath(t *testing.T) {
	sandbox(t)
	p := filepath.Join(t.TempDir(), "x")
	other := p
	if runtime.GOOS == "windows" {
		other = strings.ToUpper(p)
	}
	if err := pinDir("a", p); err != nil {
		t.Fatal(err)
	}
	if err := pinDir("b", other); err != nil {
		t.Fatal(err)
	}
	if rules := readDirRules(); len(rules) != 1 || rules[0].name != "b" {
		t.Errorf("rules = %+v, want a single rule for b", rules)
	}
}

func TestSetEnv(t *testing.T) {
	in := []string{"A=1", envConfig + "=/old", "B=2"}
	if runtime.GOOS == "windows" {
		in = append(in, strings.ToLower(envConfig)+"=/older")
	}
	got := setEnv(in, envConfig, "/new")
	want := []string{"A=1", "B=2", envConfig + "=/new"}
	if !slices.Equal(got, want) {
		t.Errorf("setEnv = %q, want %q", got, want)
	}
}

func TestExpandHome(t *testing.T) {
	h, _ := os.UserHomeDir()
	if got := expandHome("~/x"); got != filepath.Join(h, "x") {
		t.Errorf("expandHome(~/x) = %q", got)
	}
	if runtime.GOOS == "windows" {
		if got := expandHome(`~\x`); got != filepath.Join(h, "x") {
			t.Errorf(`expandHome(~\x) = %q`, got)
		}
	}
}
