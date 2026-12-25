//go:build !linux

package deploy

import (
	"context"
	"errors"
	"io"
	"sbts/internal/config"
)

func Run(context.Context, io.Writer, config.Config, []byte, bool) error {
	return errors.New("install 仅支持 Linux，请在目标 VPS 上执行；离线校验请使用 validate")
}
func Uninstall(context.Context, io.Reader, io.Writer, bool, bool) error {
	return errors.New("uninstall 仅支持 Linux，请在目标 VPS 上执行")
}
