// Windows native Keep Awake utility. No external dependencies.
package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user                        = syscall.NewLazyDLL("user32.dll")
	kernel                      = syscall.NewLazyDLL("kernel32.dll")
	gdi                         = syscall.NewLazyDLL("gdi32.dll")
	setState                    = kernel.NewProc("SetThreadExecutionState")
	create                      = user.NewProc("CreateWindowExW")
	def                         = user.NewProc("DefWindowProcW")
	setText                     = user.NewProc("SetWindowTextW")
	enableWindow                = user.NewProc("EnableWindow")
	send                        = user.NewProc("SendMessageW")
	destroy                     = user.NewProc("DestroyWindow")
	postQuit                    = user.NewProc("PostQuitMessage")
	status, onButton, offButton uintptr
	active                      bool
)

const (
	continuous      = 0x80000000
	systemRequired  = 1
	displayRequired = 2
	wmCreate        = 1
	wmDestroy       = 2
	wmClose         = 0x10
	wmCommand       = 0x111
	wmSetFont       = 0x30
)

type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndClass struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}

func w(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func message(hwnd uintptr, body string) {
	user.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(w(body))), uintptr(unsafe.Pointer(w("Keep Awake"))), 0x10)
}
func update(hwnd uintptr, want bool) {
	flags := uintptr(continuous)
	if want {
		flags |= systemRequired | displayRequired
	}
	result, _, _ := setState.Call(flags)
	if result == 0 {
		message(hwnd, "Windows did not accept the power request. The previous state has not been changed.")
		return
	}
	active = want
	if active {
		setText.Call(status, uintptr(unsafe.Pointer(w("Status: ENABLED - display and system awake"))))
		enableWindow.Call(onButton, 0)
		enableWindow.Call(offButton, 1)
	} else {
		setText.Call(status, uintptr(unsafe.Pointer(w("Status: DISABLED - normal power settings"))))
		enableWindow.Call(onButton, 1)
		enableWindow.Call(offButton, 0)
	}
}
func control(parent uintptr, class, title string, style uintptr, x, y, width, height, id int, instance uintptr) uintptr {
	h, _, _ := create.Call(0, uintptr(unsafe.Pointer(w(class))), uintptr(unsafe.Pointer(w(title))), 0x50000000|style, uintptr(x), uintptr(y), uintptr(width), uintptr(height), parent, uintptr(id), instance, 0)
	font, _, _ := gdi.NewProc("GetStockObject").Call(17)
	send.Call(h, wmSetFont, font, 1)
	return h
}
func wndProc(hwnd uintptr, messageID uint32, wp, lp uintptr) uintptr {
	switch messageID {
	case wmCreate:
		instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
		control(hwnd, "STATIC", "Presentation Keep Awake", 0, 18, 15, 370, 24, 0, instance)
		status = control(hwnd, "STATIC", "Status: DISABLED - normal power settings", 0, 18, 49, 370, 24, 0, instance)
		onButton = control(hwnd, "BUTTON", "Enable", 0x10000, 18, 82, 174, 32, 101, instance)
		offButton = control(hwnd, "BUTTON", "Disable", 0x10000, 204, 82, 174, 32, 102, instance)
		control(hwnd, "STATIC", "Minimize to keep running. Close to restore normal power settings.", 0, 18, 128, 360, 38, 0, instance)
		control(hwnd, "STATIC", "Security-enforced locking is not overridden.", 0, 18, 174, 360, 25, 0, instance)
		if status == 0 || onButton == 0 || offButton == 0 {
			return ^uintptr(0)
		}
		enableWindow.Call(offButton, 0)
		update(hwnd, true)
		return 0
	case wmCommand:
		if (wp>>16)&0xffff == 0 {
			switch wp & 0xffff {
			case 101:
				update(hwnd, true)
				return 0
			case 102:
				update(hwnd, false)
				return 0
			}
		}
	case wmClose:
		destroy.Call(hwnd)
		return 0
	case wmDestroy:
		setState.Call(continuous)
		postQuit.Call(0)
		return 0
	}
	r, _, _ := def.Call(hwnd, uintptr(messageID), wp, lp)
	return r
}
func main() {
	runtime.LockOSThread() // Execution-state requests are associated with this OS thread.
	defer setState.Call(continuous)
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := user.NewProc("LoadIconW").Call(0, 32512)
	className := w("PresentationKeepAwakeWindow")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), WndProc: syscall.NewCallback(wndProc), Instance: instance, Icon: icon, IconSm: icon, Cursor: cursor, Background: 16, ClassName: className}
	atom, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		message(0, "Could not register the application window.")
		return
	}
	// Caption, system menu, minimize box; no resizing.
	hwnd, _, _ := create.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(w("Keep Awake"))), 0x00CA0000, 0x80000000, 0x80000000, 420, 250, 0, 0, instance, 0)
	if hwnd == 0 {
		message(0, "Could not create the application window.")
		return
	}
	user.NewProc("ShowWindow").Call(hwnd, 5)
	user.NewProc("UpdateWindow").Call(hwnd)
	var m msg
	for {
		r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
}
