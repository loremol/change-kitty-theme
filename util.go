package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func getSymbolicLinks(kittyConfigPath string) []os.DirEntry {
	var symlinks []os.DirEntry
	files, err := os.ReadDir(kittyConfigPath)
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range files {
		if file.Type() == fs.ModeSymlink {
			symlinks = append(symlinks, file)
		}
	}
	return symlinks
}

func reloadKittyConfig() error {
	kittyPID, err := parseKittyPID(os.Getenv("KITTY_PID"))
	if err != nil {
		return err
	}
	if err := syscall.Kill(kittyPID, syscall.SIGUSR1); err != nil {
		return fmt.Errorf("reload Kitty (PID %d): %w", kittyPID, err)
	}
	return nil
}

func parseKittyPID(value string) (int, error) {
	// Unix pid_t is signed 32-bit
	pid, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid KITTY_PID %q: %w", value, err)
	}
	if pid <= 0 {
		return 0, fmt.Errorf("invalid KITTY_PID %q: must be a positive PID", value)
	}
	return int(pid), nil
}

func advanceFileTimestamp(target string) error {
	stamp := time.Now()
	if err := os.Chtimes(target, stamp, stamp); err != nil {
		return fmt.Errorf("advance theme timestamp: %w", err)
	}
	return nil
}

// kittyColorCode returns the OSC selector to pass to hotChangeColor.
func kittyColorCode(name string) (string, error) {
	switch name {
	case "foreground":
		return "10", nil
	case "background":
		return "11", nil
	case "cursor":
		return "12", nil
	case "selection_background":
		return "17", nil
	case "selection_foreground":
		return "19", nil
	}

	if number, ok := strings.CutPrefix(name, "color"); ok {
		index, err := strconv.Atoi(number)
		if err == nil && index >= 0 && index <= 255 && number == strconv.Itoa(index) {
			return "4;" + number, nil
		}
	}

	return "", fmt.Errorf("unsupported Kitty color key %q", name)
}

// color must be comprehensive of the # prefix
func hotChangeColor(colorCode string, color string) {
	fmt.Printf("\033]%s;%s\033\\",colorCode,color)
}
