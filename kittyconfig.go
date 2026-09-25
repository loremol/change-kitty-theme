package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type KittyConfig interface {
	ConfigPath() string
	AvailableThemes() map[KittyThemeType]string
	CurrentThemes() map[KittyThemeType]string
}

type kittyConfig struct {
	config_path      string
	available_themes map[KittyThemeType]string
	current_themes   map[KittyThemeType]string
}

func (kc *kittyConfig) retrieveConfigPath() string {
	var home_path, err = os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Can't find user home dir")
	}
	var kitty_path string = home_path + "/.config/kitty/"
	kc.config_path = kitty_path
	return kitty_path
}

func (kc *kittyConfig) retrieveAvailableThemes() []string {
	var availableThemes []string
	files, err := os.ReadDir(kc.config_path)
	if err != nil {
		log.Fatal("Couldn't read files from kitty config dir.")
	}
	for _, file := range files {
		if file.Type().IsRegular() &&
			strings.HasSuffix(file.Name(), ".conf") &&
			!isReservedFilename(file.Name()) {
			conf_extension_length := 5 // .conf
			filename_without_extension := file.Name()[:len(file.Name())-conf_extension_length]
			availableThemes = append(availableThemes, filename_without_extension)
		}
	}
	return availableThemes
}

func (kc *kittyConfig) retrieveCurrentThemes() map[KittyThemeType]string {
	current_themes := make(map[KittyThemeType]string)
	var symlinks = getSymbolicLinks(kc.config_path)
	for _, symlink := range symlinks {
		if isReservedThemeFilename(symlink.Name()) {
			theme, err := mapFilenameToTheme(symlink.Name())
			if err != nil {
				continue
			}
			themeName, err := filepath.EvalSymlinks(kc.config_path + symlink.Name())
			if err != nil {
				log.Fatal("error in evaluating symlinks")
			}
			current_themes[theme] = themeName
		}
	}
	return current_themes
}

func (kc *kittyConfig) changeTheme(themeType KittyThemeType, newTheme string) error {
	if newTheme == "" || newTheme != filepath.Base(newTheme) || newTheme == "." || newTheme == ".." {
		return errors.New("theme name must be a filename without an extension")
	}

	var symlink_filename KittyReservedFilename
	switch themeType {
	case LightTheme:
		symlink_filename = LightThemeFilename
	case DarkTheme:
		symlink_filename = DarkThemeFilename
	case NoPreferenceTheme:
		symlink_filename = NoPreferenceThemeFilename
	default:
		return fmt.Errorf("unsupported theme type: %s", themeType)
	}

	target := filepath.Join(kc.config_path, newTheme+".conf")
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("missing theme %q: %w", newTheme, err)
	}
	if !info.Mode().IsRegular() || isReservedFilename(newTheme+".conf") {
		return fmt.Errorf("theme %q is not an available theme file", newTheme)
	}

	symlinkPath := filepath.Join(kc.config_path, string(symlink_filename))

	if existing, err := os.Lstat(symlinkPath); err == nil { // symlink already exist -- remove it before
		if existing.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("refusing to replace %q: not a symlink", symlinkPath)
		}
		if err := os.Remove(symlinkPath); err != nil {
			return fmt.Errorf("delete theme symlink: %w", err)
		}
	}

	if err := os.Symlink(target, symlinkPath); err != nil {
		return fmt.Errorf("create symlink: %w", err)
	}

	if err := advanceFileTimestamp(target); err != nil {
		return err
	}
	return nil
}
