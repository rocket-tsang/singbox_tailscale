//go:build !linux

package core

import "os"

func trustedOwner(os.FileInfo) bool { return false }
