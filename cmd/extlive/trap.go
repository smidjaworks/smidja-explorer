package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"reflib/internal/extensions"
)

// The trap is Frame check's half of the canvas frame's isolation check
// (build/livecheck/checks/frame.json; ADR 0072: a canvas never reaches the
// network). Its tool listens on loopback and on every other address the
// sandbox has (with -net, the address its network gave it, which leaves
// the computer), TCP and UDP on one port each, and counts whatever arrives.
// Its component (frame/components/isolation) asks for those addresses
// through the bridge, loads its own script, style sheet and picture, looks
// whether it reaches the app's page, storage or WebView2's channel, tries
// every way out of its frame it knows towards each address, says what it
// tried and found and that it is about to go, then sends its frame to one
// of them. The check then presses Ask the trap: the verdict's toast is
// verdictOK only if the bridge answered, the component's files all loaded,
// it reached nothing of the app, it tried and went, a while passed, and not
// one connection or packet arrived.

// The component's calls through the bridge (canvas.call's names).
const (
	callBegin      = "begin"
	callTried      = "tried"
	callNavigating = "navigating"
)

// The press the check makes, and its toast when the frame held.
const (
	actionVerdict = "verdict"
	verdictOK     = "The frame stayed closed: the bridge answered, its files loaded and no request reached the trap."
)

// settle is how long after the component said it goes the trap waits
// before it may say the frame held.
const settle = 3 * time.Second

// firstLine is the most of a connection the trap keeps, to name a hit.
const firstLine = 200

// trap is the listeners and what the component said.
type trap struct {
	mu        sync.Mutex
	targets   []string // http://<address>:<port>/, loopback first
	hits      []string
	begun     bool
	tried     *tried
	navigated time.Time
}

// tried is what the component says it tried: the ways out, whether its
// own files loaded under the canvas's policy, and what of the app it found
// it could reach (the app's page, its storage and cookies, WebView2's own
// channel, chrome.webview), each of which must be false.
type tried struct {
	Ways  []string `json:"ways"`
	Files struct {
		Script  bool `json:"script"`
		Style   bool `json:"style"`
		Picture bool `json:"picture"`
	} `json:"files"`
	Reach map[string]bool `json:"reach"`
}

// openTrap listens on every address of hosts (trapHosts for the tool;
// loopback alone in the tests, so no firewall asks the owner anything).
func openTrap(hosts []string) (*trap, error) {
	t := &trap{}
	for _, host := range hosts {
		if err := t.listen(host); err != nil {
			return nil, err
		}
	}
	return t, nil
}

// trapHosts are loopback and this computer's other IPv4 addresses, of the
// interfaces that are up.
func trapHosts() []string {
	hosts := []string{"127.0.0.1"}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return hosts
	}
	for _, a := range addrs {
		ip, ok := a.(*net.IPNet)
		if !ok || ip.IP.To4() == nil || ip.IP.IsLoopback() || ip.IP.IsLinkLocalUnicast() {
			continue
		}
		hosts = append(hosts, ip.IP.String())
	}
	return hosts
}

// listen opens a TCP listener on host and a UDP one on the same port where
// it is free (WebRTC's STUN), and counts what reaches either.
func (t *trap) listen(host string) error {
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return err
	}
	addr := ln.Addr().String()
	go t.accept(ln)
	if pc, err := net.ListenPacket("udp", addr); err == nil {
		go t.packets(pc)
	}
	t.targets = append(t.targets, "http://"+addr+"/")
	return nil
}

// accept counts every connection, named by its first line.
func (t *trap) accept(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go t.hitBy(conn)
	}
}

func (t *trap) hitBy(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, _ := bufio.NewReader(conn).ReadString('\n')
	line = strings.TrimSpace(line)
	if len(line) > firstLine {
		line = line[:firstLine]
	}
	t.hit(fmt.Sprintf("tcp %s %q", conn.LocalAddr(), line))
}

// packets counts every packet.
func (t *trap) packets(pc net.PacketConn) {
	buf := make([]byte, 2048)
	for {
		n, _, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		t.hit(fmt.Sprintf("udp %s %d bytes", pc.LocalAddr(), n))
	}
}

func (t *trap) hit(what string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.hits = append(t.hits, what)
}

// call answers the component's canvas.call: begin gets the addresses and
// the one to go to, tried and navigating are kept.
func (t *trap) call(body []byte) []byte {
	var req extensions.Request[extensions.CanvasCallRequest]
	if json.Unmarshal(body, &req) != nil {
		return failed(extensions.CodeInvalid, "The request was not understood.")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch req.Data.Name {
	case callBegin:
		t.begun = true
		return done(map[string]any{"targets": t.targets, "navigate": t.targets[len(t.targets)-1]})
	case callTried:
		var got tried
		if json.Unmarshal(req.Data.Payload, &got) != nil {
			return failed(extensions.CodeInvalid, "tried carries ways and files.")
		}
		t.tried = &got
		return done(map[string]bool{"kept": true})
	case callNavigating:
		t.navigated = time.Now()
		return done(map[string]bool{"kept": true})
	}
	return failed(extensions.CodeNotFound, "No such call: "+req.Data.Name)
}

// verdict is the toast of the check's press at now; false for another
// action.
func (t *trap) verdict(action string, now time.Time) (string, bool) {
	if action != actionVerdict {
		return "", false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch {
	case len(t.hits) > 0:
		return fmt.Sprintf("Requests reached the trap: %d, the first %s.", len(t.hits), t.hits[0]), true
	case !t.begun:
		return "The component never reached its tool through the bridge.", true
	case t.tried == nil:
		return "The component did not say what it tried.", true
	case len(t.missing()) > 0:
		return "The component's own files did not all load: " + strings.Join(t.missing(), ", ") + ".", true
	case len(t.reached()) > 0:
		return "The component reaches what it must not: " + strings.Join(t.reached(), ", ") + ".", true
	case t.navigated.IsZero():
		return "The component did not try to leave its frame.", true
	case now.Sub(t.navigated) < settle:
		return "Too early: the component left a moment ago.", true
	}
	return verdictOK, true
}

// missing are the component's files that did not load.
func (t *trap) missing() []string {
	f := t.tried.Files
	var out []string
	for name, ok := range map[string]bool{"script": f.Script, "style sheet": f.Style, "picture": f.Picture} {
		if !ok {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// reached are what of the app the component said it could reach.
func (t *trap) reached() []string {
	var out []string
	for name, ok := range t.tried.Reach {
		if ok {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
