package loopback

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"
)

type stall struct{}

func (stall) Error() string   { return "i/o timeout" }
func (stall) Timeout() bool   { return true }
func (stall) Temporary() bool { return true }

func TestAStalledConnectIsTriedAgain(t *testing.T) {
	calls := 0
	d := dialer{connect: func(context.Context, string, string) (net.Conn, error) {
		calls++
		if calls < 3 {
			return nil, stall{}
		}
		c, _ := net.Pipe()
		return c, nil
	}}
	conn, err := d.tries(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil {
		t.Fatalf("tries: %v", err)
	}
	_ = conn.Close()
	if calls != 3 {
		t.Errorf("connects = %d, want 3", calls)
	}
}

func TestARefusedConnectIsNotTriedAgain(t *testing.T) {
	calls := 0
	d := dialer{connect: func(context.Context, string, string) (net.Conn, error) {
		calls++
		return nil, syscall.ECONNREFUSED
	}}
	if _, err := d.tries(context.Background(), "tcp", "127.0.0.1:1"); !errors.Is(err, syscall.ECONNREFUSED) {
		t.Fatalf("err = %v, want refused", err)
	}
	if calls != 1 {
		t.Errorf("connects = %d, want 1", calls)
	}
}

func TestStallingConnectsGiveUp(t *testing.T) {
	calls := 0
	d := dialer{connect: func(context.Context, string, string) (net.Conn, error) {
		calls++
		return nil, stall{}
	}}
	if _, err := d.tries(context.Background(), "tcp", "127.0.0.1:1"); !timedOut(err) {
		t.Fatalf("err = %v, want a timeout", err)
	}
	if calls != connectTries {
		t.Errorf("connects = %d, want %d", calls, connectTries)
	}
}
