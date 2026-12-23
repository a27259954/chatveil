// Package fonts lists the installed font families through GDI.
package fonts

import (
	"slices"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	gdi32        = windows.NewLazySystemDLL("gdi32.dll")
	getDC        = user32.NewProc("GetDC")
	releaseDC    = user32.NewProc("ReleaseDC")
	enumFamilies = gdi32.NewProc("EnumFontFamiliesExW")
)

// logFont mirrors LOGFONTW.
type logFont struct {
	_        [5]int32
	_        [3]byte
	CharSet  byte
	_        [4]byte
	FaceName [32]uint16
}

const defaultCharset = 1

var (
	mu    sync.Mutex
	found map[string]struct{}
	// Callbacks can never be freed, so create a single one.
	callback = syscall.NewCallback(func(lf *logFont, _, _, _ uintptr) uintptr {
		// Names starting with '@' are variants for vertical text.
		if name := windows.UTF16ToString(lf.FaceName[:]); name != "" && !strings.HasPrefix(name, "@") {
			found[name] = struct{}{}
		}
		return 1
	})
)

func Families() []string {
	mu.Lock()
	defer mu.Unlock()
	found = map[string]struct{}{}
	dc, _, _ := getDC.Call(0)
	if dc == 0 {
		return nil
	}
	defer releaseDC.Call(0, dc)
	lf := logFont{CharSet: defaultCharset}
	enumFamilies.Call(dc, uintptr(unsafe.Pointer(&lf)), callback, 0, 0)

	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return names
}
