package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// A command's flags: each by its names, with whether it takes a value.
type flagSpec struct {
	names  []string // "-r", "--recursive"
	valued bool
}

// command is one of smidja's commands: how it is used, its flags, how many
// words it takes, and what it does with them.
type command struct {
	name  string
	usage string // the line smidja help shows
	flags []flagSpec
	// min and max are how many words it takes; max -1 is any. A loose
	// command takes a word that looks like a flag it lacks as a word: a
	// search's "-tag" leaves out.
	min, max int
	loose    bool
	run      func(c *call) int
}

// parsed is a command line split into its flags and words.
type parsed struct {
	flags map[string]string // by the flag's first name; "" for a flag without a value
	words []string
}

func (p parsed) has(name string) bool { _, ok := p.flags[name]; return ok }

func (p parsed) value(name string) string { return p.flags[name] }

// number is a flag's value as a number, or def when not given.
func (p parsed) number(name string, def int) (int, error) {
	v, ok := p.flags[name]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s takes a number above 0", name)
	}
	return n, nil
}

// errUsage is wrong use: the message says what.
var errUsage = errors.New("wrong use")

// parse splits a command's arguments into flags and words; a flag may
// stand anywhere, "--" ends them.
func (cmd command) parse(args []string) (parsed, error) {
	p := parsed{flags: map[string]string{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			p.words = append(p.words, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			p.words = append(p.words, arg)
			continue
		}
		used, err := cmd.flag(&p, args, i)
		if err != nil {
			return p, err
		}
		i += used
	}
	if len(p.words) < cmd.min || (cmd.max >= 0 && len(p.words) > cmd.max) {
		return p, fmt.Errorf("%w: %s", errUsage, cmd.usage)
	}
	return p, nil
}

// flag reads the flag at args[i] into p: how many more arguments it used.
func (cmd command) flag(p *parsed, args []string, i int) (int, error) {
	name, value, inline := strings.Cut(args[i], "=")
	spec, ok := cmd.spec(name)
	switch {
	case !ok && cmd.loose:
		p.words = append(p.words, args[i])
		return 0, nil
	case !ok:
		return 0, fmt.Errorf("%w: %s has no flag %s", errUsage, cmd.name, name)
	case !spec.valued && inline:
		return 0, fmt.Errorf("%w: %s takes no value", errUsage, name)
	case !spec.valued:
		p.flags[spec.names[0]] = ""
		return 0, nil
	case inline:
		p.flags[spec.names[0]] = value
		return 0, nil
	case i+1 >= len(args):
		return 0, fmt.Errorf("%w: %s takes a value", errUsage, name)
	}
	p.flags[spec.names[0]] = args[i+1]
	return 1, nil
}

// spec is the flag of a name.
func (cmd command) spec(name string) (flagSpec, bool) {
	for _, f := range cmd.flags {
		for _, n := range f.names {
			if n == name {
				return f, true
			}
		}
	}
	return flagSpec{}, false
}
