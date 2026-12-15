package windows

import (
	"net"
	"os"
	"testing"
)

func TestListenerOn(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"127.0.0.1:0", "0.0.0.0:0"} {
		l, err := net.Listen("tcp4", address)
		if err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		if pid, err := (native{}).ListenerOn(port); err != nil || pid != os.Getpid() {
			t.Errorf("on %s: process %d, %v; want this one, %d", l.Addr(), pid, err, os.Getpid())
		}
		_ = l.Close()
	}
	if pid, err := (native{}).ListenerOn(0); err != nil || pid != 0 {
		t.Errorf("nobody's port: process %d, %v", pid, err)
	}
}
