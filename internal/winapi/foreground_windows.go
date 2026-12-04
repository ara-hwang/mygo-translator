//go:build windows

package winapi

var (
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

// EnsureForeground switches to a shown window if ordinary focus was denied.
// Call on the window's UI thread after a user-triggered shortcut.
func EnsureForeground(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground == hwnd {
		return
	}
	// Windows permits SetForegroundWindow after Alt input. Don't release an
	// Alt key that the user is physically holding for a customized shortcut.
	if !keyIsDown(vkMenu) {
		sendKey(vkMenu, true)
		sendKey(vkMenu, false)
	}
	procSetForegroundWindow.Call(hwnd)
}
