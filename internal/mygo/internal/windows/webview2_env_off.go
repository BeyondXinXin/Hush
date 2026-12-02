//go:build windows && amd64

package windows

import (
	"errors"

	"github.com/BeyondXinXin/Hush/internal/mygo/internal/platform"
)

// Hush uses native surfaces for every window.
const webViewBuilt = false

// backendName is the backend's Name.
const backendName = "windows"

var errBuiltWithoutWebView = errors.New("Hush only supports native window content")

// startEnvironment fails: a window or web view that shows a page, and a
// cookie call, report errBuiltWithoutWebView (NewWindow panics with it).
func (b *Backend) startEnvironment(*platform.WindowOptions) error {
	return errBuiltWithoutWebView
}

// WebViewAvailable reports false: the app was built without WebView2.
func (b *Backend) WebViewAvailable() bool { return false }
