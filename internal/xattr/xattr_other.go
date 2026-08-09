//go:build !linux && !darwin

package xattr

import "errors"

// Enabled reports whether extended attribute lookups are supported on
// this platform.
const Enabled = false

// List always reports no attributes on unsupported platforms.
func List(path string) ([]Attribute, error) {
	return nil, nil
}

// Get always fails on unsupported platforms.
func Get(path, name string) (string, error) {
	return "", errors.New("extended attributes not supported on this platform")
}
