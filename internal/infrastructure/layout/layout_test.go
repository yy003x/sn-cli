package layout

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveUsesSNCLIHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "custom")
	t.Setenv(HomeEnv, home)
	paths, err := Resolve()
	if err != nil {
		t.Fatal(err)
	}
	home, err = CanonicalHome(home)
	if err != nil {
		t.Fatal(err)
	}
	if paths.Home != home || paths.ConfigDir != filepath.Join(home, "configs") ||
		paths.SessionsDir != filepath.Join(home, "sessions") ||
		paths.LogsDir != filepath.Join(home, "logs") ||
		paths.StateDir != filepath.Join(home, "state") ||
		paths.AuthFile != filepath.Join(home, "state", "auth.json") {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}

func TestCanonicalHomeUnifiesParentAliasesAndRejectsHomeSymlink(
	t *testing.T,
) {
	root := t.TempDir()
	realParent := filepath.Join(root, "real")
	if err := os.MkdirAll(realParent, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(realParent, alias); err != nil {
		t.Fatal(err)
	}
	throughAlias := filepath.Join(alias, "home")
	canonical, err := CanonicalHome(throughAlias)
	if err != nil {
		t.Fatal(err)
	}
	canonicalRealParent, err := filepath.EvalSymlinks(realParent)
	if err != nil {
		t.Fatal(err)
	}
	if canonical != filepath.Join(canonicalRealParent, "home") {
		t.Fatalf("canonical home=%s", canonical)
	}
	aliasPaths, err := FromHome(throughAlias)
	if err != nil {
		t.Fatal(err)
	}
	realPaths, err := FromHome(filepath.Join(realParent, "home"))
	if err != nil {
		t.Fatal(err)
	}
	if aliasPaths != realPaths {
		t.Fatalf(
			"alias paths diverged: %#v %#v", aliasPaths, realPaths,
		)
	}
	if err := os.MkdirAll(realPaths.Home, 0o700); err != nil {
		t.Fatal(err)
	}
	directAlias := filepath.Join(root, "home-link")
	if err := os.Symlink(realPaths.Home, directAlias); err != nil {
		t.Fatal(err)
	}
	if _, err := CanonicalHome(directAlias); err == nil {
		t.Fatal("direct home symlink was accepted")
	}
}
