package base

import "log"

// LogError logs what went wrong after a change that went through.
func LogError(what string, err error) {
	if err != nil {
		log.Printf("%s: %v", what, err)
	}
}
