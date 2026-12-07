package windows

import (
	"bytes"
	"testing"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// A browser's drag of a picture, as Chrome and Firefox give it: a file
// without a path, its address and the HTML dragged, by registered formats.

// fakeWeb is an IDataObject answering the formats in held with global
// memory, and FileContents with stream as an IStream when it is set.
type fakeWeb struct {
	vtbl   *[12]uintptr
	held   map[uint16][]byte
	stream *fakeStream
}

const dvFormatEtc = 0x80040064 // DV_E_FORMATETC

func newFakeWeb(held map[uint16][]byte, stream *fakeStream) *fakeWeb {
	table := &[12]uintptr{}
	table[vtGetData] = windows.NewCallback(func(this *fakeWeb, f *formatEtc, out *stgMedium) uintptr {
		if this.stream != nil && f.Format == webFormat(cfNameContents) && f.Tymed&tymedIStream != 0 {
			this.stream.refs++
			*out = stgMedium{Tymed: tymedIStream, Data: uintptr(unsafe.Pointer(this.stream))}
			return sOK
		}
		b, ok := this.held[f.Format]
		if !ok {
			return dvFormatEtc
		}
		*out = stgMedium{Tymed: tymedHGlobal, Data: global(b)}
		return sOK
	})
	table[vtQueryGetData] = windows.NewCallback(func(this *fakeWeb, f *formatEtc) uintptr {
		if _, ok := this.held[f.Format]; ok {
			return sOK
		}
		return dvFormatEtc
	})
	return &fakeWeb{vtbl: table, held: held, stream: stream}
}

// global is a block of global memory holding b, as ReleaseStgMedium frees.
func global(b []byte) uintptr {
	mem, _, _ := procGlobalAlloc.Call(0x42, uintptr(len(b))) // GMEM_MOVEABLE | GMEM_ZEROINIT
	ptr, _, _ := procGlobalLock.Call(mem)
	_, _, _ = procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	_, _, _ = procGlobalUnlock.Call(mem)
	return mem
}

// fakeStream is an IStream that reads its bytes a few at a time.
type fakeStream struct {
	vtbl *[4]uintptr
	data []byte
	refs int
}

func newFakeStream(data []byte) *fakeStream {
	table := &[4]uintptr{}
	table[0] = windows.NewCallback(func(*fakeStream, uintptr, uintptr) uintptr { return eNoInterface })
	table[1] = windows.NewCallback(func(this *fakeStream) uintptr { this.refs++; return uintptr(this.refs) })
	table[2] = windows.NewCallback(func(this *fakeStream) uintptr { this.refs--; return uintptr(this.refs) })
	table[vtRead] = windows.NewCallback(func(this *fakeStream, into *byte, size uint32, n *uint32) uintptr {
		k := min(int(size), len(this.data), 7)
		copy(unsafe.Slice(into, size), this.data[:k])
		this.data = this.data[k:]
		*n = uint32(k)
		if k == 0 {
			return 1 // S_FALSE: the end
		}
		return sOK
	})
	return &fakeStream{vtbl: table, data: data}
}

// group is a FileGroupDescriptorW naming one file.
func group(name string) []byte {
	b := make([]byte, 4+descriptorSize)
	b[0] = 1
	units := windows.StringToUTF16(name)
	copy(b[4+descriptorHead:], unsafe.Slice((*byte)(unsafe.Pointer(&units[0])), 2*len(units)))
	return b
}

// wide is text as UTF-16 with its zero.
func wide(s string) []byte {
	units := windows.StringToUTF16(s)
	return unsafe.Slice((*byte)(unsafe.Pointer(&units[0])), 2*len(units))
}

// webRecorder keeps what the target told of a browser's drag.
type webRecorder struct {
	recorder
	name    string
	address string
	entered bool
	picture contracts.WebPicture
}

func (r *webRecorder) drag() contracts.FileDrag {
	d := r.recorder.drag()
	d.EnterWeb = func(name, address string, at contracts.DragPoint) { r.name, r.address, r.entered = name, address, true }
	d.DropWeb = func(p contracts.WebPicture, at contracts.DragPoint) { r.picture = p }
	return d
}

func registeredWeb(t *testing.T, r *webRecorder) *dropTarget {
	t.Helper()
	target := registered(t, &r.recorder)
	target.drag = r.drag()
	return target
}

func dragAndDrop(target *dropTarget, data unsafe.Pointer, keys uintptr) uint32 {
	effect := uint32(dropCopy | dropMove)
	invoke(target, vtEnter, uintptr(data), keys, screenPoint(150, 260), uintptr(unsafe.Pointer(&effect)))
	entered := effect
	effect = dropCopy | dropMove
	invoke(target, vtDrop, uintptr(data), keys, screenPoint(150, 260), uintptr(unsafe.Pointer(&effect)))
	return entered
}

func TestAPictureFromABrowserIsToldWithItsNameBytesAndAddress(t *testing.T) {
	r := &webRecorder{recorder: recorder{taken: true}}
	target := registeredWeb(t, r)
	png := []byte("\x89PNG\r\n\x1a\nthe picture")
	data := newFakeWeb(map[uint16][]byte{
		webFormat(cfNameGroup):    group("cat.png"),
		webFormat(cfNameContents): png,
		webFormat(cfNameURL):      wide("https://example.com/i/cat.png"),
		webFormat(cfNameHTML):     []byte("Version:0.9\r\n<img src=\"cat.png\">\x00"),
	}, nil)
	effect := dragAndDrop(target, unsafe.Pointer(data), mkShift)
	if !r.entered || r.name != "cat.png" {
		t.Fatalf("entered %v named %q", r.entered, r.name)
	}
	if effect != dropCopy {
		t.Fatalf("effect %d: a browser's picture is copied, Shift or not", effect)
	}
	p := r.picture
	if p.Name != "cat.png" || !bytes.Equal(p.Data, png) || p.URL != "https://example.com/i/cat.png" || p.HTML != "Version:0.9\r\n<img src=\"cat.png\">" {
		t.Fatalf("dropped %+v", p)
	}
}

func TestAPictureHandedOverAsAStreamIsReadToItsEnd(t *testing.T) {
	r := &webRecorder{recorder: recorder{taken: true}}
	target := registeredWeb(t, r)
	want := bytes.Repeat([]byte("abcdefghij"), 10)
	stream := newFakeStream(append([]byte{}, want...))
	data := newFakeWeb(map[uint16][]byte{webFormat(cfNameGroup): group("a.webp")}, stream)
	dragAndDrop(target, unsafe.Pointer(data), 0)
	if !bytes.Equal(r.picture.Data, want) {
		t.Fatalf("read %q", r.picture.Data)
	}
	if stream.refs != 0 {
		t.Fatalf("the stream is held %d more times", stream.refs)
	}
}

func TestALinkAloneIsToldWithItsAddress(t *testing.T) {
	r := &webRecorder{recorder: recorder{taken: true}}
	target := registeredWeb(t, r)
	data := newFakeWeb(map[uint16][]byte{webFormat(cfNameURL): wide("https://example.com/a/b%20c.jpg?x=1")}, nil)
	dragAndDrop(target, unsafe.Pointer(data), 0)
	if r.name != "" || r.address != "https://example.com/a/b%20c.jpg?x=1" || r.picture.URL != "https://example.com/a/b%20c.jpg?x=1" || r.picture.Data != nil {
		t.Fatalf("named %q, dropped %+v", r.name, r.picture)
	}
}

func TestABrowsersPictureWhereThePageTakesNothingIsNotDropped(t *testing.T) {
	r := &webRecorder{recorder: recorder{taken: false}}
	target := registeredWeb(t, r)
	data := newFakeWeb(map[uint16][]byte{webFormat(cfNameHTML): []byte("<img src=x>\x00")}, nil)
	if effect := dragAndDrop(target, unsafe.Pointer(data), 0); effect != dropNone {
		t.Fatalf("effect %d where nothing takes it", effect)
	}
	if !r.entered || r.picture.HTML != "" {
		t.Fatalf("entered %v, dropped %+v", r.entered, r.picture)
	}
}
