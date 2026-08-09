//go:build !linux

package fsx

// MountPointInfo always reports "not a mount point" on platforms other
// than Linux. The reference implementation also supports macOS here by
// shelling out to the "mount" command; that's deliberately out of scope
// for lsgo's --mounts support for now.
func MountPointInfo(path string) (label string, ok bool) {
	return "", false
}
