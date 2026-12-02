package terminal

import (
	"github.com/BeyondXinXin/Hush/internal/mygo/plugins/terminal/internal/vt"
	"github.com/BeyondXinXin/Hush/internal/terminalasset"
)

// Load initializes the embedded Ghostty library when the first terminal opens.
func Load() error {
	if vt.Loaded() {
		return nil
	}
	file, err := terminalasset.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	return vt.Load(file.Name())
}
