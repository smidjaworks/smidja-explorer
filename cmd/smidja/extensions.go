package main

import (
	"strings"

	"reflib/internal/instance"
	"reflib/internal/shape"
)

// smidja extensions list, on and off (ADR 0072): the extensions the owner
// added, and their switches, asked of the app.

func runExtensions(c *call) int {
	return do(c, instance.Request{Command: instance.CmdExtensions}, showExtensions)
}

func runExtensionsOn(c *call) int { return c.switchExtensions(instance.CmdExtensionsOn) }

func runExtensionsOff(c *call) int { return c.switchExtensions(instance.CmdExtensionsOff) }

// switchExtensions switches the extension named, or with none the switch
// for all, and prints the list as it then is.
func (c *call) switchExtensions(cmd string) int {
	req := instance.Request{Command: cmd}
	if len(c.words) == 1 {
		req.Extension = c.words[0]
	}
	return do(c, req, showExtensions)
}

// showExtensions prints one extension a line: its ID, on or off and why,
// whether its tool answers, its version and name, and where it is.
func showExtensions(c *call, l shape.Extensions) {
	if !l.On {
		c.say("smidja: every extension is switched off (smidja extensions on)\n")
	}
	for _, e := range l.Extensions {
		c.line(strings.Join([]string{e.ID, onOff(e), reachOf(e), e.Version, e.Name, e.FullPath + e.Address}, "\t"))
	}
}

// onOff is "on", or "off" with why.
func onOff(e shape.Extension) string {
	if e.On {
		return "on"
	}
	return strings.Join(nonEmpty("off", e.Off), " ")
}

// reachOf is whether the tool answers, with the last failure.
func reachOf(e shape.Extension) string {
	return strings.Join(nonEmpty(e.Reach, e.Failure, e.FailureCode), " ")
}
