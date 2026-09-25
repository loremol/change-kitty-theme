package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChangeThemeCreatesAutoThemeLinks(t *testing.T) {
	for _, tc := range []struct {
		name     string
		kind     KittyThemeType
		filename string
	}{
		{"light", LightTheme, "light-theme.auto.conf"},
		{"dark", DarkTheme, "dark-theme.auto.conf"},
		{"no preference", NoPreferenceTheme, "no-preference-theme.auto.conf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			theme := filepath.Join(dir, "solarized.conf")
			if err := os.WriteFile(theme, []byte("theme"), 0600); err != nil {
				t.Fatal(err)
			}
			kc := kittyConfig{config_path: dir}
			if err := kc.changeTheme(tc.kind, "solarized"); err != nil {
				t.Fatal(err)
			}
			got, err := os.Readlink(filepath.Join(dir, tc.filename))
			if err != nil {
				t.Fatal(err)
			}
			if got != theme {
				t.Fatalf("link target = %q, want %q", got, theme)
			}
		})
	}
}

func TestChangeThemeReplacesExistingSymlink(t *testing.T) {
	dir := t.TempDir()
	newTheme := filepath.Join(dir, "new.conf")
	if err := os.WriteFile(newTheme, nil, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "dark-theme.auto.conf")
	if err := os.Symlink(filepath.Join(dir, "old.conf"), link); err != nil {
		t.Fatal(err)
	}
	kc := kittyConfig{config_path: dir}
	if err := kc.changeTheme(DarkTheme, "new"); err != nil {
		t.Fatal(err)
	}
	got, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if got != newTheme {
		t.Fatalf("link target = %q, want %q", got, newTheme)
	}
}

func TestChangeThemePreservesRegularFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "new.conf"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "light-theme.auto.conf")
	if err := os.WriteFile(link, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	kc := kittyConfig{config_path: dir}
	if err := kc.changeTheme(LightTheme, "new"); err == nil {
		t.Fatal("expected error for regular file destination")
	}
	got, err := os.ReadFile(link)
	if err != nil || string(got) != "keep" {
		t.Fatalf("destination changed: %q, %v", got, err)
	}
}

func TestChangeThemeRejectsMissingTheme(t *testing.T) {
	dir := t.TempDir()
	kc := kittyConfig{config_path: dir}
	if err := kc.changeTheme(LightTheme, "missing"); err == nil {
		t.Fatal("expected error for missing theme")
	}
	if _, err := os.Lstat(filepath.Join(dir, "light-theme.auto.conf")); !os.IsNotExist(err) {
		t.Fatalf("unexpected destination: %v", err)
	}
}

func TestChangeThemeRejectsUnsupportedTypes(t *testing.T) {
	for _, kind := range []KittyThemeType{ForcedTheme, "unknown"} {
		t.Run(string(kind), func(t *testing.T) {
			dir := t.TempDir()
			kc := kittyConfig{config_path: dir}
			if err := kc.changeTheme(kind, "solarized"); err == nil {
				t.Fatal("expected error for unsupported theme type")
			}
		})
	}
}
