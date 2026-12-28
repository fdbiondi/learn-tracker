// Package config loads ~/.config/learn/config.toml (2b). The file is
// optional: without it the defaults are used and nothing is created.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/fdbiondi/learning-tracker/internal/importer/youtube"
)

// Defaults (2b / 2c).
const (
	DefaultVaultPath     = "/home/fdbiondi/Documentos/Obsidian Vault/"
	DefaultCoursesDir    = "4 Resources/Learning/Courses"
	DefaultAutoMark      = true
	DefaultDoneThreshold = 90
	DefaultYtLang        = "es"
	EnvVault             = "LEARN_VAULT"
)

// Config is the effective configuration.
type Config struct {
	VaultPath     string   `toml:"vault_path"`
	CoursesDir    string   `toml:"courses_dir"`
	AutoMark      bool     `toml:"auto_mark"`
	DoneThreshold int      `toml:"done_threshold"`
	YtDlp         string   `toml:"yt_dlp"`        // yt-dlp path ("" = PATH)
	YtKeepLangs   []string `toml:"yt_keep_langs"` // playlist titles kept in these original languages
	YtLang        string   `toml:"yt_lang"`       // else translated to this one ("" = YouTube's default)

	File    string            `toml:"-"` // path of the config file
	Loaded  bool              `toml:"-"` // whether the file exists
	Sources map[string]string `toml:"-"` // key -> "default" | "archivo" | "LEARN_VAULT" | "--vault"
}

// DefaultYtKeepLangs are the original languages whose playlist titles are
// kept untranslated.
func DefaultYtKeepLangs() []string { return []string{"es", "en"} }

// Path returns the config file path ($XDG_CONFIG_HOME/learn/config.toml).
func Path() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "learn", "config.toml"), nil
}

// Load reads the config file (if any) and applies LEARN_VAULT and the
// --vault flag (flagVault, "" = not given), in that order of precedence.
func Load(flagVault string) (*Config, error) {
	c := &Config{
		VaultPath:     DefaultVaultPath,
		CoursesDir:    DefaultCoursesDir,
		AutoMark:      DefaultAutoMark,
		DoneThreshold: DefaultDoneThreshold,
		YtKeepLangs:   DefaultYtKeepLangs(),
		YtLang:        DefaultYtLang,
		Sources:       map[string]string{},
	}
	for _, k := range []string{"vault_path", "courses_dir", "auto_mark", "done_threshold", "yt_dlp", "yt_keep_langs", "yt_lang"} {
		c.Sources[k] = "default"
	}
	path, err := Path()
	if err != nil {
		return nil, err
	}
	c.File = path
	if _, err := os.Stat(path); err == nil {
		md, err := toml.DecodeFile(path, c)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		c.Loaded = true
		for _, k := range md.Keys() {
			c.Sources[k.String()] = "archivo"
		}
		if und := md.Undecoded(); len(und) > 0 {
			return nil, fmt.Errorf("%s: claves desconocidas: %v", path, und)
		}
	}
	if v := os.Getenv(EnvVault); v != "" {
		c.VaultPath, c.Sources["vault_path"] = v, EnvVault
	}
	if flagVault != "" {
		c.VaultPath, c.Sources["vault_path"] = flagVault, "--vault"
	}
	c.VaultPath = expandHome(c.VaultPath)
	c.YtDlp = expandHome(c.YtDlp)
	if c.CoursesDir == "" || filepath.IsAbs(c.CoursesDir) || strings.HasPrefix(filepath.Clean(c.CoursesDir), "..") {
		return nil, fmt.Errorf("courses_dir debe ser una ruta relativa dentro del vault: %q", c.CoursesDir)
	}
	if c.DoneThreshold < 1 || c.DoneThreshold > 100 {
		return nil, fmt.Errorf("done_threshold fuera de rango (1–100): %d", c.DoneThreshold)
	}
	return c, nil
}

// CoursesPath is <vault_path>/<courses_dir>.
func (c *Config) CoursesPath() string {
	return filepath.Join(c.VaultPath, c.CoursesDir)
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

// YouTube is the yt-dlp fetcher configured by yt_dlp, yt_keep_langs and
// yt_lang.
func (c *Config) YouTube() youtube.Fetcher {
	return youtube.Fetcher{Bin: c.YtDlp, KeepLangs: c.YtKeepLangs, Lang: c.YtLang}
}
