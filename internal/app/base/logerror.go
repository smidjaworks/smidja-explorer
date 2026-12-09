package base

import "reflib/internal/applog"

// logger is the log of what base does for every feature.
var logger = applog.For("app")

// LogError logs what went wrong after a change that went through.
func LogError(what string, err error) {
	if err != nil {
		logger.Error(what, "err", err)
	}
}
