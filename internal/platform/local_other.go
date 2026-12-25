//go:build !windows

package platform

import (
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"reflib/internal/contracts"
)

// ListenLocal serves a Unix socket in the temporary folder, by name.
func (machine) ListenLocal(name string) (contracts.LocalListener, error) {
	l, err := net.Listen("unix", localSocket(name))
	if err != nil {
		return nil, err
	}
	return socketListener{l}, nil
}

func (machine) DialLocal(name string) (io.ReadWriteCloser, error) {
	conn, err := net.Dial("unix", localSocket(name))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
		return nil, contracts.ErrNoListener
	}
	return conn, err
}

// localSocket is the socket's path for a name.
func localSocket(name string) string { return filepath.Join(os.TempDir(), name+".sock") }

// socketListener is a Unix socket's listener as a LocalListener. A failed
// accept (no descriptor free, a client gone) leaves the socket listening, so
// Accept may be called again.
type socketListener struct{ l net.Listener }

func (s socketListener) Accept() (io.ReadWriteCloser, error) {
	conn, err := s.l.Accept()
	if errors.Is(err, net.ErrClosed) {
		return nil, contracts.ErrListenerClosed
	}
	return conn, err
}

func (s socketListener) Close() error { return s.l.Close() }

func (machine) StartApart(program string, args ...string) error {
	cmd := exec.Command(program, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
