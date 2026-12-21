//go:build windows

package launch

import (
	"context"
	"runtime"

	"golang.org/x/sys/windows"
)

// platformOpenURL invokes ShellExecuteW with lpDirectory left nil so a URL is
// passed to the registered HTTPS handler without setting a bogus directory.
func platformOpenURL(_ context.Context, rawURL string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const coinit = windows.COINIT_APARTMENTTHREADED | windows.COINIT_DISABLE_OLE1DDE
	if err := windows.CoInitializeEx(0, coinit); err == nil {
		defer windows.CoUninitialize()
	}
	target, err := windows.UTF16PtrFromString(rawURL)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL)
}
