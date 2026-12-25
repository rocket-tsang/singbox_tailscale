package core

import (
	"os"
	"syscall"
)

func trustedOwner(info os.FileInfo) bool {
	return info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid())
}
