//go:build !windows

package app

import (
	"context"
	"errors"

	"mygo-translator/internal/core"
)

const appUpdateSupported = false

func startAppUpdate(context.Context, core.AppRelease, func(int64, int64)) error {
	return errors.New("in-app updates are only supported on Windows")
}
