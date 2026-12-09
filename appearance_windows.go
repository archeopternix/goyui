package yui

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/gogpu/ui/plugin"
	"github.com/gogpu/ui/widget"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func systemAppearanceProfile() Theme { return Windows11 }

const personalizeKey = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

var systemSansSerif = sync.OnceValue(func() string {
	dir, err := windows.GetWindowsDirectory()
	if err != nil {
		return ""
	}
	assets := plugin.NewDefaultPluginContext().Assets
	for _, file := range []struct{ name, family string }{
		{"SegoeUIVar.ttf", "Segoe UI Variable"}, {"segoeui.ttf", "Segoe UI"},
	} {
		data, err := os.ReadFile(filepath.Join(dir, "Fonts", file.name))
		if err == nil && assets.LoadFont(file.family, data) == nil {
			return file.family
		}
	}
	return ""
})

func readSystemPreferences() systemPreferences {
	var p systemPreferences
	key, err := registry.OpenKey(registry.CURRENT_USER, personalizeKey, registry.QUERY_VALUE)
	if err == nil {
		if light, _, err := key.GetIntegerValue("AppsUseLightTheme"); err == nil {
			p.dark = light == 0
		}
		_ = key.Close()
	}

	var color, opaque uint32
	dwm := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetColorizationColor")
	if dwm.Find() == nil {
		result, _, _ := dwm.Call(uintptr(unsafe.Pointer(&color)), uintptr(unsafe.Pointer(&opaque)))
		if int32(result) >= 0 {
			p.accent = color & 0xffffff
		}
	}

	user32 := windows.NewLazySystemDLL("user32.dll")
	parameters := user32.NewProc("SystemParametersInfoW")
	if parameters.Find() == nil {
		const getHighContrast = 0x0042
		const getClientAreaAnimation = 0x1042
		contrast := struct {
			size, flags uint32
			scheme      *uint16
		}{}
		contrast.size = uint32(unsafe.Sizeof(contrast))
		ok, _, _ := parameters.Call(getHighContrast, uintptr(contrast.size), uintptr(unsafe.Pointer(&contrast)), 0)
		p.highContrast = ok != 0 && contrast.flags&1 != 0
		var animate uint32
		ok, _, _ = parameters.Call(getClientAreaAnimation, 0, uintptr(unsafe.Pointer(&animate)), 0)
		p.reducedMotion = ok != 0 && animate == 0
	}
	if p.highContrast {
		getColor := user32.NewProc("GetSysColor")
		p.background = systemColor(getColor, 5)   // COLOR_WINDOW
		p.text = systemColor(getColor, 8)         // COLOR_WINDOWTEXT
		p.disabled = systemColor(getColor, 17)    // COLOR_GRAYTEXT
		p.selection = systemColor(getColor, 13)   // COLOR_HIGHLIGHT
		p.onSelection = systemColor(getColor, 14) // COLOR_HIGHLIGHTTEXT
	}
	return p
}

func systemColor(proc *windows.LazyProc, index uintptr) widget.Color {
	bgr, _, _ := proc.Call(index)
	return widget.Hex(uint32(bgr&0xff)<<16 | uint32(bgr&0xff00) | uint32(bgr>>16)&0xff)
}

func watchSystemAppearance(changed func(context.Context)) func() {
	stopEvent, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		handles := []windows.Handle{stopEvent}
		var keys []registry.Key
		for _, path := range []string{personalizeKey, `Software\Microsoft\Windows\DWM`, `Control Panel\Accessibility`} {
			key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.NOTIFY)
			if err != nil {
				continue
			}
			event, err := windows.CreateEvent(nil, 0, 0, nil)
			if err != nil {
				_ = key.Close()
				continue
			}
			if notifyAppearanceKey(key, event) != nil {
				_ = key.Close()
				_ = windows.CloseHandle(event)
				continue
			}
			defer windows.CloseHandle(event)
			defer key.Close()
			keys = append(keys, key)
			handles = append(handles, event)
		}
		for len(keys) > 0 {
			result, err := windows.WaitForMultipleObjects(handles, false, windows.INFINITE)
			if err != nil || result <= windows.WAIT_OBJECT_0 || result >= windows.WAIT_OBJECT_0+uint32(len(handles)) {
				return
			}
			index := int(result - windows.WAIT_OBJECT_0)
			if notifyAppearanceKey(keys[index-1], handles[index]) != nil {
				return
			}
			changed(ctx)
		}
	}()
	return func() {
		cancel()
		_ = windows.SetEvent(stopEvent)
		<-done
		_ = windows.CloseHandle(stopEvent)
	}
}

func notifyAppearanceKey(key registry.Key, event windows.Handle) error {
	const filters = windows.REG_NOTIFY_CHANGE_LAST_SET | windows.REG_NOTIFY_THREAD_AGNOSTIC
	return windows.RegNotifyChangeKeyValue(windows.Handle(key), true, filters, event, true)
}
