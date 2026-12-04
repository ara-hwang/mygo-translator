//go:build !windows

package winapi

import (
	"context"
	"fmt"

	"offline-translator/internal/core"
)

const SupportsDoubleTap = false

func ObserveDoubleTap(core.HotkeyCombo) (<-chan uint32, func(), error) {
	return nil, nil, fmt.Errorf("이 플랫폼에서는 두 번 누르기 단축키를 지원하지 않습니다.")
}

func ReadDoubleTapCopy(context.Context, uint32) string { return "" }
