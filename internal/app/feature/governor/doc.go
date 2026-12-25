// Package governor holds back the background work (ADR 0021, 0047 §12): the
// looks at the machine and the holds of light and heavy work (governor.go),
// the freeing of the card beside them (freeing.go),
// the card's use by others and the app's own processes (governor_gpu.go),
// the limits (limits.go), the switches and the heavy work's rules
// (rules.go). The settings that store them stay in internal/app (pauses.go,
// settingslimits.go).
package governor

import "reflib/internal/applog"

var logger = applog.For("governor")
