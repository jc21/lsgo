package xattr

import (
	"strings"
	"syscall"
)

// Enabled reports whether extended attribute lookups are supported on
// this platform.
const Enabled = true

// List returns the extended attributes set on path.
func List(path string) ([]Attribute, error) {
	size, err := syscall.Listxattr(path, nil)
	if err != nil {
		return nil, err
	}
	if size == 0 {
		return nil, nil
	}

	buf := make([]byte, size)
	n, err := syscall.Listxattr(path, buf)
	if err != nil {
		return nil, err
	}

	var attrs []Attribute
	for _, name := range strings.Split(string(buf[:n]), "\x00") {
		if name == "" {
			continue
		}
		valSize, err := syscall.Getxattr(path, name, nil)
		if err != nil {
			valSize = 0
		}
		attrs = append(attrs, Attribute{Name: name, Size: valSize})
	}
	return attrs, nil
}

// Get returns the value of a single named extended attribute (e.g.
// "security.selinux" for the -Z/--context column) as a string, trimmed
// of the trailing NUL byte the kernel often includes.
func Get(path, name string) (string, error) {
	size, err := syscall.Getxattr(path, name, nil)
	if err != nil {
		return "", err
	}
	if size == 0 {
		return "", nil
	}

	buf := make([]byte, size)
	n, err := syscall.Getxattr(path, name, buf)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(buf[:n]), "\x00"), nil
}
