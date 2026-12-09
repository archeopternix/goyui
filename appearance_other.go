//go:build !windows

package yui

import "context"

func systemAppearanceProfile() Theme { return Fluent }

func systemSansSerif() string { return "" }

func readSystemPreferences() systemPreferences { return systemPreferences{} }

func watchSystemAppearance(func(context.Context)) func() { return func() {} }
