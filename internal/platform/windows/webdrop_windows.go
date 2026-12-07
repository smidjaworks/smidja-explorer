package windows

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// A picture dragged from a web browser (board 136). It has no path: the
// browser hands it over as a file without one (FileGroupDescriptorW and
// FileContents), with its address (UniformResourceLocatorW) and the HTML
// dragged ("HTML Format"). Which of them a browser gives differs; the app
// takes the picture from the first that has it.

// MaxWebPicture is the most bytes a picture from a browser is read to;
// one larger is not taken.
const MaxWebPicture = 256 << 20

// The media a browser may hand a file's contents over in.
const (
	tymedIStream = 4
	vtRead       = 3 // IStream::Read
	streamChunk  = 1 << 20
)

// The registered formats of a browser's drag, by name.
const (
	cfNameGroup    = "FileGroupDescriptorW"
	cfNameContents = "FileContents"
	cfNameURL      = "UniformResourceLocatorW"
	cfNameHTML     = "HTML Format"
)

var (
	webFormatsOnce sync.Once
	webFormats     map[string]uint16
)

// webFormat is the number the system gave a registered format; 0 when it
// could not be had.
func webFormat(name string) uint16 {
	webFormatsOnce.Do(func() {
		webFormats = map[string]uint16{}
		for _, n := range []string{cfNameGroup, cfNameContents, cfNameURL, cfNameHTML} {
			p, err := windows.UTF16PtrFromString(n)
			if err != nil {
				continue
			}
			r, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(p)))
			webFormats[n] = uint16(r)
		}
	})
	return webFormats[name]
}

// fileDescriptorW is the start of FILEDESCRIPTORW: the fields before the
// name are skipped by their size.
const (
	descriptorHead = 72  // dwFlags to nFileSizeLow
	descriptorName = 260 // cFileName, in UTF-16 units
	descriptorSize = descriptorHead + 2*descriptorName
)

// webName says whether a drag carries a picture from a browser, and the
// name and the address it gives it, either of them "".
func webName(data unsafe.Pointer) (name, address string, ok bool) {
	if data == nil {
		return "", "", false
	}
	name, named := groupName(data)
	address = wideText(data, webFormat(cfNameURL))
	if named || address != "" || hasFormat(data, webFormat(cfNameHTML)) {
		return name, address, true
	}
	return "", "", false
}

// readWeb reads what a browser's drag carries, once it is dropped.
func readWeb(data unsafe.Pointer) contracts.WebPicture {
	var p contracts.WebPicture
	if data == nil {
		return p
	}
	if name, ok := groupName(data); ok {
		p.Name = name
		p.Data = fileContents(data)
	}
	p.URL = wideText(data, webFormat(cfNameURL))
	p.HTML = narrowText(data, webFormat(cfNameHTML))
	return p
}

// groupName is the name of the first file of a FileGroupDescriptorW.
func groupName(data unsafe.Pointer) (string, bool) {
	block := globalBytes(data, webFormat(cfNameGroup))
	if len(block) < 4+descriptorSize {
		return "", false
	}
	count := *(*uint32)(unsafe.Pointer(&block[0]))
	if count == 0 {
		return "", false
	}
	start := 4 + descriptorHead
	units := unsafe.Slice((*uint16)(unsafe.Pointer(&block[start])), descriptorName)
	return windows.UTF16ToString(units), true
}

// fileContents reads the first file's bytes, by either medium; nil when
// the browser gives none or more than MaxWebPicture.
func fileContents(data unsafe.Pointer) []byte {
	medium, ok := getData(data, webFormat(cfNameContents), 0, tymedHGlobal|tymedIStream)
	if !ok {
		return nil
	}
	defer medium.release()
	switch medium.Tymed {
	case tymedHGlobal:
		return lockedBytes(medium.Data, MaxWebPicture)
	case tymedIStream:
		// The field holds the stream's pointer: read as one, not converted.
		return streamBytes(*(*unsafe.Pointer)(unsafe.Pointer(&medium.Data)), MaxWebPicture)
	}
	return nil
}

// streamBytes reads an IStream to its end; nil past limit or on a failure.
func streamBytes(stream unsafe.Pointer, limit int) []byte {
	table := *(**[4]uintptr)(stream)
	var out []byte
	buf := make([]byte, streamChunk)
	for {
		n := onHeap(uint32(0))
		hr, _, _ := syscall.SyscallN(table[vtRead], uintptr(stream),
			uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(n)))
		if int32(hr) < 0 {
			return nil
		}
		out = append(out, buf[:*n]...)
		if len(out) > limit {
			return nil
		}
		if hr == sFalse || *n == 0 {
			return out
		}
	}
}

// hasFormat says whether the data object has a format in global memory,
// without reading it (IDataObject::QueryGetData).
func hasFormat(data unsafe.Pointer, format uint16) bool {
	if format == 0 {
		return false
	}
	f := onHeap(formatEtc{Format: format, Aspect: dvAspectContent, Index: -1, Tymed: tymedHGlobal})
	table := *(**[8]uintptr)(data)
	hr, _, _ := syscall.SyscallN(table[vtQueryGetData], uintptr(data), uintptr(unsafe.Pointer(f)))
	return hr == sOK
}

// vtQueryGetData is IDataObject::QueryGetData.
const vtQueryGetData = 5

// maxWebText is the most bytes of a group, an address or HTML that are read.
const maxWebText = 4 << 20

// globalBytes reads a format held in global memory, up to maxWebText past
// which it is not read at all; nil when there is none.
func globalBytes(data unsafe.Pointer, format uint16) []byte {
	if format == 0 {
		return nil
	}
	medium, ok := getData(data, format, -1, tymedHGlobal)
	if !ok {
		return nil
	}
	defer medium.release()
	if medium.Tymed != tymedHGlobal {
		return nil
	}
	return lockedBytes(medium.Data, maxWebText)
}

// lockedBytes copies global memory; nil when it is empty or larger than limit.
func lockedBytes(h uintptr, limit int) []byte {
	size, _, _ := procGlobalSize.Call(h)
	if size == 0 || size > uintptr(limit) {
		return nil
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return nil
	}
	defer call(procGlobalUnlock, h)
	out := make([]byte, size)
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&out[0])), p, size) // copied while locked
	return out
}

// wideText reads a format of UTF-16 text, up to its first zero.
func wideText(data unsafe.Pointer, format uint16) string {
	b := globalBytes(data, format)
	if len(b) < 2 {
		return ""
	}
	units := unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), len(b)/2)
	return strings.TrimSpace(windows.UTF16ToString(units))
}

// narrowText reads a format of UTF-8 text, up to its first zero.
func narrowText(data unsafe.Pointer, format uint16) string {
	b := globalBytes(data, format)
	if i := strings.IndexByte(string(b), 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}
