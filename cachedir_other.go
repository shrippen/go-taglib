//go:build !unix

package taglib

// ownDir trusts the temporary folder, which belongs to the user here.
func ownDir(string) error { return nil }
