package globals

import "fmt"

// Debug enables verbose logging. Set PN_MCU_DEBUG=1 to turn it on.
var Debug bool

// Debugf logs a message only when Debug is enabled.
func Debugf(format string, args ...any) {
	if !Debug || Logger == nil {
		return
	}

	Logger.Info("[DEBUG] " + fmt.Sprintf(format, args...))
}
