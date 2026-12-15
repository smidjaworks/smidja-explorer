package windows

import (
	"encoding/binary"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

// tcpListeners is TCP_TABLE_OWNER_PID_LISTENER: the listening sockets with
// the process of each.
const tcpListeners = 3

// tcpRow is MIB_TCPROW_OWNER_PID. The address and the port are in the
// network's byte order, the port in the first two bytes of its four.
type tcpRow struct {
	state      uint32
	localAddr  [4]byte
	localPort  [4]byte
	remoteAddr [4]byte
	remotePort [4]byte
	pid        uint32
}

// ListenerOn looks the port up in the system's table of listening sockets.
// One on 127.0.0.1 itself goes before one on every address, as the system
// gives it the connections.
func (native) ListenerOn(port int) (int, error) {
	rows, err := listeners()
	if err != nil {
		return 0, err
	}
	anywhere := 0
	for _, r := range rows {
		if int(binary.BigEndian.Uint16(r.localPort[:])) != port {
			continue
		}
		switch r.localAddr {
		case [4]byte{127, 0, 0, 1}:
			return int(r.pid), nil
		case [4]byte{}:
			anywhere = int(r.pid)
		}
	}
	return anywhere, nil
}

// listeners reads the table of the IPv4 sockets that listen, asking again
// while it grows between its size and its rows.
func listeners() ([]tcpRow, error) {
	size := uint32(16 << 10)
	for range 5 {
		// Whole uint32s, so the table lies as the system aligns it.
		buf := make([]uint32, size/4+1)
		size = uint32(len(buf) * 4)
		code, _, _ := procGetExtendedTCPTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)),
			0, windows.AF_INET, tcpListeners, 0)
		switch err := windows.Errno(code); err {
		case windows.ERROR_SUCCESS:
			// The number of rows, then the rows.
			return unsafe.Slice((*tcpRow)(unsafe.Pointer(&buf[1])), buf[0]), nil
		case windows.ERROR_INSUFFICIENT_BUFFER:
		default:
			return nil, err
		}
	}
	return nil, errors.New("the table of listening sockets kept growing")
}
