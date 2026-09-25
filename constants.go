package main

import (
	"errors"
	"slices"
)

type KittyThemeType string

const (
	NoPreferenceTheme KittyThemeType = "no-preference-theme"
	LightTheme        KittyThemeType = "light-theme"
	DarkTheme         KittyThemeType = "dark-theme"
	ForcedTheme       KittyThemeType = "forced-theme"
)

type KittyReservedFilename string

const (
	NoPreferenceThemeFilename KittyReservedFilename = "no-preference-theme.auto.conf"
	LightThemeFilename        KittyReservedFilename = "light-theme.auto.conf"
	DarkThemeFilename         KittyReservedFilename = "dark-theme.auto.conf"
	ConfigurationFilename     KittyReservedFilename = "kitty.conf"
)

var reservedFilenames = [...]KittyReservedFilename{NoPreferenceThemeFilename, LightThemeFilename, DarkThemeFilename, ConfigurationFilename}
var kittyThemeFilenames = [...]KittyReservedFilename{NoPreferenceThemeFilename, LightThemeFilename, DarkThemeFilename}

// If a filename is one of kitty's used filenames
func isReservedFilename(filename string) bool {
	typed_filename := KittyReservedFilename(filename)
	if slices.Contains(reservedFilenames[:], typed_filename) {
		return true
	} else {
		return false
	}
}

// If a filename is used by kitty to automatically pick a theme
func isReservedThemeFilename(filename string) bool {
	typed_filename := KittyReservedFilename(filename)
	if slices.Contains(kittyThemeFilenames[:], typed_filename) {
		return true
	} else {
		return false
	}
}

// Filename should be a reserved filename
func mapFilenameToTheme(filename string) (KittyThemeType, error) {
	if !slices.Contains(reservedFilenames[:], KittyReservedFilename(filename)) {
		return ForcedTheme, errors.New("filename is not a reserved filename of kitty")
	}

	switch KittyReservedFilename(filename) {
	case NoPreferenceThemeFilename:
		return NoPreferenceTheme, nil
	case LightThemeFilename:
		return LightTheme, nil
	case DarkThemeFilename:
		return DarkTheme, nil
	case ConfigurationFilename:
		return ForcedTheme, errors.New("filename is the reserved configuration filename")
	default:
		return ForcedTheme, errors.New("invalid filename")
	}

}
