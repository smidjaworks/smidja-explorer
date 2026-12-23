package runtime

import (
	"crypto/rand"
	"regexp"
	"strconv"
	"strings"
)

// imagePattern is an image reference as Docker reads it: a name of lower
// case parts (a registry with its port first), then a tag, a digest, or
// both. Nothing that could read as a flag or hold a space.
var imagePattern = regexp.MustCompile(
	`^[a-z0-9]+(?:[._-][a-z0-9]+)*(?::[0-9]+)?(?:/[a-z0-9]+(?:[._-][a-z0-9]+)*)*` +
		`(?::[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?(@sha256:[a-f0-9]{64})?$`)

// imageRef says whether image is a reference, and whether it is pinned by
// its digest; a tag alone is accepted, and Result.Pinned says so.
func imageRef(image string) (pinned, ok bool) {
	m := imagePattern.FindStringSubmatch(image)
	if m == nil {
		return false, false
	}
	return m[1] != "", true
}

// containerName is the name a tool's container runs under, new for each
// start so a container left by the last one never stands in the way:
// smidja-ext-<id>-<random>, the id kept to what Docker allows in a name.
func containerName(id string) string {
	return containerBase(id) + strings.ToLower(rand.Text()[:10])
}

// containerBase is a container's name before its random end:
// smidja-ext-<id>-.
func containerBase(id string) string {
	safe := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '-'
	}, id)
	return containerPrefix + safe + "-"
}

// containerPrefix starts the name of every tool's container.
const containerPrefix = "smidja-ext-"

// ToolContainer says whether name is one containerName could give.
func ToolContainer(name string) bool { return toolContainer.MatchString(name) }

var toolContainer = regexp.MustCompile(`^` + containerPrefix + `[A-Za-z0-9._-]*-[a-z0-9]{10}$`)

// dockerArgs are the docker CLI's arguments for a tool: the container
// removed when it stops, its port bound to loopback only, the port and
// the key handed in. The key's value is never in the arguments: "-e
// SMIDJA_KEY" passes the CLI's own SMIDJA_KEY, which the starter sets in
// its environment as for every tool, so no log or process list shows it.
// No flag widens what the container may do: no --privileged, no volume,
// no host network.
func dockerArgs(run Run, name, port string, args []string) []string {
	inside := strconv.Itoa(run.Port)
	out := []string{
		"run", "--rm", "--name", name,
		"-p", "127.0.0.1:" + port + ":" + inside,
		"-e", PortVariable + "=" + inside,
		"-e", KeyVariable,
		run.Image,
	}
	return append(out, args...)
}

// The environment variables that carry a tool's port and its key.
const (
	PortVariable = "SMIDJA_PORT"
	KeyVariable  = "SMIDJA_KEY"
)

// dockerStops are the commands, each run with the docker program, that
// end a tool's container: ending the CLI does not always end it. stop
// gives it a few seconds; rm -f takes it if stop could not.
func dockerStops(name string) [][]string {
	return [][]string{{"stop", "--time", "5", name}, {"rm", "-f", name}}
}
