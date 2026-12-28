package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDefaultsWithoutFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv(EnvVault, "")
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Loaded || c.VaultPath != DefaultVaultPath || c.CoursesDir != DefaultCoursesDir || !c.AutoMark || c.DoneThreshold != 90 ||
		!reflect.DeepEqual(c.YtKeepLangs, []string{"es", "en"}) || c.YtLang != "es" || c.YouTube().Lang != "es" {
		t.Errorf("config = %+v", c)
	}
	if _, err := os.Stat(c.File); !os.IsNotExist(err) {
		t.Error("Load must not create the config file")
	}
}

func TestPrecedence(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	os.MkdirAll(filepath.Join(dir, "learn"), 0o755)
	os.WriteFile(filepath.Join(dir, "learn", "config.toml"), []byte("vault_path = \"/file\"\ncourses_dir = \"Cursos\"\nauto_mark = false\nyt_dlp = \"~/bin/yt-dlp\"\nyt_keep_langs = [\"en\"]\nyt_lang = \"\"\n"), 0o644)

	t.Setenv(EnvVault, "")
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if c.VaultPath != "/file" || c.CoursesDir != "Cursos" || c.AutoMark || c.Sources["vault_path"] != "archivo" || c.Sources["done_threshold"] != "default" {
		t.Errorf("file: %+v", c)
	}
	if home, _ := os.UserHomeDir(); c.YtDlp != filepath.Join(home, "bin", "yt-dlp") || c.Sources["yt_dlp"] != "archivo" {
		t.Errorf("yt_dlp = %q (%s)", c.YtDlp, c.Sources["yt_dlp"])
	}
	if yt := c.YouTube(); !reflect.DeepEqual(yt.KeepLangs, []string{"en"}) || yt.Lang != "" || yt.Bin != c.YtDlp || c.Sources["yt_lang"] != "archivo" {
		t.Errorf("youtube: %+v", yt)
	}
	if c.CoursesPath() != "/file/Cursos" {
		t.Errorf("CoursesPath = %q", c.CoursesPath())
	}

	t.Setenv(EnvVault, "/env")
	c, _ = Load("")
	if c.VaultPath != "/env" || c.Sources["vault_path"] != EnvVault {
		t.Errorf("env: %+v", c)
	}
	c, _ = Load("/flag")
	if c.VaultPath != "/flag" || c.Sources["vault_path"] != "--vault" {
		t.Errorf("flag: %+v", c)
	}
}

func TestInvalid(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv(EnvVault, "")
	os.MkdirAll(filepath.Join(dir, "learn"), 0o755)
	for _, body := range []string{"courses_dir = \"/abs\"", "courses_dir = \"../out\"", "unknown = 1", "done_threshold = 0"} {
		os.WriteFile(filepath.Join(dir, "learn", "config.toml"), []byte(body), 0o644)
		if _, err := Load(""); err == nil {
			t.Errorf("%q should fail", body)
		}
	}
}
