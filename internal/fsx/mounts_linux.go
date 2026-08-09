package fsx

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	mountsOnce sync.Once
	mountsMap  map[string]string // absolute mount path -> source device
)

// loadMounts parses /proc/mounts once per process. Like GitCache's
// discovery walk, this is intentionally read once and cached rather than
// re-read per query -- the mount table changing mid-listing isn't a case
// worth handling.
func loadMounts() map[string]string {
	mountsOnce.Do(func() {
		mountsMap = make(map[string]string)

		f, err := os.Open("/proc/mounts")
		if err != nil {
			return
		}
		defer func() { _ = f.Close() }()

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 2 {
				continue
			}
			device := unescapeMountField(fields[0])
			mountPoint := unescapeMountField(fields[1])
			mountsMap[filepath.Clean(mountPoint)] = device
		}
	})
	return mountsMap
}

// unescapeMountField undoes the octal escaping getmntent-style files use
// for spaces, tabs, newlines, and backslashes within a field.
func unescapeMountField(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	replacer := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return replacer.Replace(s)
}

// MountPointInfo reports the source device for path, when path is itself
// (exactly) a mount point -- not merely contained within one.
func MountPointInfo(path string) (label string, ok bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	label, ok = loadMounts()[filepath.Clean(abs)]
	return label, ok
}
