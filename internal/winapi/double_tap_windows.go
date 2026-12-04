//go:build windows

package winapi

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"offline-translator/internal/core"
)

const (
	SupportsDoubleTap = true
	whKeyboardLL      = 13
	wmQuit            = 0x0012
	llkhfUp           = 0x80
)

var (
	procSetWindowsHook    = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHook = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHook      = user32.NewProc("CallNextHookEx")
	procGetMessage        = user32.NewProc("GetMessageW")
	procPeekMessage       = user32.NewProc("PeekMessageW")
	procPostThreadMessage = user32.NewProc("PostThreadMessageW")
	procGetAsyncKeyState  = user32.NewProc("GetAsyncKeyState")
	activeDoubleTap       atomic.Pointer[doubleTapHook]
	doubleTapCallback     = syscall.NewCallback(observeDoubleTap)
)

type keyboardHookEvent struct {
	vk, scanCode, flags, milliseconds uint32
	extra                             uintptr
}

type hookMessage struct {
	window         uintptr
	message        uint32
	wParam, lParam uintptr
	milliseconds   uint32
	x, y           int32
	private        uint32
}

type doubleTapHook struct {
	target    uint32
	required  uint8
	modifiers uint8
	detector  core.DoubleTapDetector
	baseline  uint32
	copies    chan uint32
}

var sideModifiers = [...]uint32{0xA2, 0xA3, 0xA0, 0xA1, 0xA4, 0xA5, vkLWin, vkRWin}

func modifierMask(combo core.HotkeyCombo) uint8 {
	var mask uint8
	for i, on := range [...]bool{combo.Ctrl, combo.Shift, combo.Alt, combo.Win} {
		if on {
			mask |= 1 << (2 * i)
		}
	}
	return mask
}

func doubleTapVirtualKey(key string) uint32 {
	key = core.NormalizeHotkeyKey(key)
	if len(key) == 1 {
		k := key[0]
		switch {
		case 'a' <= k && k <= 'z':
			return uint32(k - 'a' + 'A')
		case '0' <= k && k <= '9':
			return uint32(k)
		}
	}
	if len(key) >= 2 && key[0] == 'f' {
		if n, err := strconv.Atoi(key[1:]); err == nil && n >= 1 && n <= 24 {
			return uint32(0x6F + n)
		}
	}
	return map[string]uint32{
		"space": 0x20, "tab": 0x09, "enter": 0x0D,
		";": 0xBA, "=": 0xBB, ",": 0xBC, "-": 0xBD, ".": 0xBE, "/": 0xBF, "`": 0xC0,
		"[": 0xDB, "\\": 0xDC, "]": 0xDD, "'": 0xDE,
	}[key]
}

// ObserveDoubleTap sends only clipboard sequence numbers, never keyboard input.
func ObserveDoubleTap(combo core.HotkeyCombo) (<-chan uint32, func(), error) {
	target := doubleTapVirtualKey(combo.Key)
	if target == 0 || !combo.HasModifier() {
		return nil, nil, fmt.Errorf("두 번 누르기 단축키 조합이 유효하지 않습니다.")
	}
	hook := &doubleTapHook{target: target, required: modifierMask(combo), copies: make(chan uint32, 1)}
	ready := make(chan error, 1)
	done := make(chan struct{})
	var thread uint32
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		defer close(hook.copies)
		thread = windows.GetCurrentThreadId()
		var msg hookMessage
		procPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
		if !activeDoubleTap.CompareAndSwap(nil, hook) {
			ready <- fmt.Errorf("두 번 누르기 감지가 이미 실행 중입니다.")
			return
		}
		defer activeDoubleTap.Store(nil)
		var module windows.Handle
		if err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module); err != nil {
			ready <- err
			return
		}
		handle, _, err := procSetWindowsHook.Call(whKeyboardLL, doubleTapCallback, uintptr(module), 0)
		if handle == 0 {
			ready <- err
			return
		}
		defer procUnhookWindowsHook.Call(handle)
		for i, vk := range sideModifiers {
			if keyIsDown(vk) {
				hook.modifiers |= 1 << i
			}
		}
		if keyIsDown(target) {
			hook.detector.Observe(core.DoubleTapEvent{Target: true, Down: true})
		}
		ready <- nil
		for {
			r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
		}
	}()
	if err := <-ready; err != nil {
		<-done
		return nil, nil, err
	}
	var once sync.Once
	return hook.copies, func() {
		once.Do(func() {
			select {
			case <-done:
				return
			default:
			}
			if ok, _, _ := procPostThreadMessage.Call(uintptr(thread), wmQuit, 0, 0); ok != 0 {
				<-done
			}
		})
	}, nil
}

func keyIsDown(vk uint32) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func observeDoubleTap(code int32, wParam, lParam uintptr) uintptr {
	if code == 0 {
		event := (*keyboardHookEvent)(native(lParam))
		if hook := activeDoubleTap.Load(); hook != nil && event.extra != syntheticCopyMarker {
			hook.observe(event)
		}
	}
	r, _, _ := procCallNextHook.Call(0, uintptr(code), wParam, lParam)
	return r
}

func (h *doubleTapHook) observe(event *keyboardHookEvent) {
	down := event.flags&llkhfUp == 0
	modifier := false
	for i, vk := range sideModifiers {
		if event.vk == vk {
			modifier = true
			if down {
				h.modifiers |= 1 << i
			} else {
				h.modifiers &^= 1 << i
			}
			break
		}
	}
	started, fired := h.detector.Observe(core.DoubleTapEvent{
		Target: event.vk == h.target, Modifier: modifier, Down: down,
		MatchMods:    (h.modifiers|(h.modifiers>>1))&0x55 == h.required,
		Milliseconds: event.milliseconds,
	})
	if started {
		h.baseline = clipboardSequence()
	}
	if fired {
		select {
		case h.copies <- h.baseline:
		default:
		}
	}
}

// ReadDoubleTapCopy waits for the application's copy without changing the clipboard.
func ReadDoubleTapCopy(ctx context.Context, baseline uint32) string {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	timeout := time.NewTimer(copyTimeout)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return ""
		case <-timeout.C:
			return ""
		case <-ticker.C:
			if clipboardSequence() != baseline {
				if text, err := validateCapture(readClipboardText()); ctx.Err() == nil && err == nil {
					return text
				}
			}
		}
	}
}
