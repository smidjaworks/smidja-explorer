//go:build windows

package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The system's icon for a file. The shell gives the index of the icon in its
// image lists (SHGetFileInfo); the list of the size asked for gives the icon
// (SHGetImageList, IImageList::GetIcon); its bitmaps give the pixels
// (GetIconInfo, GetDIBits), which are written as a PNG. For a type alone the
// shell is told the attributes of a plain file, so no file is opened.

var (
	gdi32                  = windows.NewLazySystemDLL("gdi32.dll")
	procSHGetFileInfo      = shell32.NewProc("SHGetFileInfoW")
	procSHGetImageList     = shell32.NewProc("SHGetImageList")
	procGetIconInfo        = user32.NewProc("GetIconInfo")
	procDestroyIcon        = user32.NewProc("DestroyIcon")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
	procGetObject          = gdi32.NewProc("GetObjectW")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	iidImageList           = windows.GUID{Data1: 0x46eb5926, Data2: 0x582e, Data3: 0x4017, Data4: [8]byte{0x9f, 0xdf, 0xe8, 0x99, 0x8d, 0xaa, 0x09, 0x50}}
	errNoIconForThis       = errors.New("the shell has no icon for this file")
	iconMu                 sync.Mutex // the shell's image lists are shared; one question at a time
)

// The shell's image lists (SHIL_*).
const (
	shilLarge      = 0
	shilSmall      = 1
	shilExtraLarge = 2
	shilJumbo      = 4
)

// The image lists of the shell, smallest first, and the size of their icons.
var iconLists = []struct{ list, size int }{
	{shilSmall, 16}, {shilLarge, 32}, {shilExtraLarge, 48}, {shilJumbo, 256},
}

const (
	shgfiSysIconIndex     = 0x4000
	shgfiUseFileAttribute = 0x10
	fileAttributeNormal   = 0x80
	vtGetIcon             = 10 // IImageList::GetIcon
	ildTransparent        = 1
	dibRGBColors          = 0
)

// SHFILEINFOW; only the index is read.
type shFileInfo struct {
	_     windows.Handle
	index int32
	_     uint32
	_     [260]uint16
	_     [80]uint16
}

// ICONINFO; only the two bitmaps are read.
type iconInfo struct {
	_, _, _ uint32
	mask    windows.Handle
	color   windows.Handle
}

// BITMAP; only the size is read.
type bitmap struct {
	_             int32
	width, height int32
	_             int32
	_, _          uint16
	_             uintptr
}

type bitmapInfoHeader struct {
	size                     uint32
	width, height            int32
	planes, bitCount         uint16
	compression, sizeImage   uint32
	xPerMeter, yPerMeter     int32
	colorsUsed, colorsImport uint32
}

// iconTries is how often FileIcon asks the shell before it gives up, and
// iconRetry the wait after the first try, doubled after each. The shell
// fills its image lists in the background, and the GDI calls and even the
// start of COM fail when the machine is short of resources (CoInitializeEx
// answered HRESULT_FROM_WIN32(ERROR_CANNOT_FIND_WND_CLASS) under load: a
// single-threaded apartment makes a hidden window). Each try runs on a new
// thread with COM started afresh, so a busy machine may need a second ask.
const (
	iconTries = 4
	iconRetry = 25 * time.Millisecond
)

// errBlankIcon says the shell gave an icon with no visible pixel: one whose
// picture it had not drawn yet.
var errBlankIcon = errors.New("the shell gave a blank icon")

// Icon gives the icon of a type (".psd") or of a file's own (a full path).
func (disk) Icon(_ context.Context, name string, size int) ([]byte, error) {
	if !filepath.IsAbs(name) && !strings.HasPrefix(name, ".") {
		return nil, fmt.Errorf("icon of %q: not a type", name)
	}
	iconMu.Lock()
	defer iconMu.Unlock()
	var (
		out []byte
		err error
	)
	wait := iconRetry
	for try := 1; ; try++ {
		err = onShellThread(func() error {
			out, err = fileIconOnce(name, size)
			return err
		})
		if err == nil || try == iconTries {
			break
		}
		time.Sleep(wait)
		wait *= 2
	}
	if errors.Is(err, errBlankIcon) {
		return out, nil // as the shell has it
	}
	return out, err
}

// fileIconOnce asks the shell once, on its thread, and writes the PNG. A
// blank icon comes back with errBlankIcon.
func fileIconOnce(name string, size int) ([]byte, error) {
	index, err := iconIndex(name)
	if err != nil {
		return nil, err
	}
	img, err := iconImage(index, listFor(size))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	if !visible(img) {
		return buf.Bytes(), errBlankIcon
	}
	return buf.Bytes(), nil
}

// visible says whether any pixel of an icon shows.
func visible(img *image.NRGBA) bool {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return true
		}
	}
	return false
}

// listFor picks the smallest list whose icons are at least size pixels.
func listFor(size int) int {
	for i, l := range iconLists {
		if l.size >= size {
			return i
		}
	}
	return len(iconLists) - 1
}

// iconIndex asks the shell where the icon of a type or a file is.
func iconIndex(name string) (int32, error) {
	flags, attrs := uintptr(shgfiSysIconIndex), uintptr(0)
	if !filepath.IsAbs(name) {
		name = "file" + name
		flags, attrs = flags|shgfiUseFileAttribute, fileAttributeNormal
	} else {
		name = plainPath(name)
	}
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	var info shFileInfo
	r, _, _ := procSHGetFileInfo.Call(uintptr(unsafe.Pointer(p)), attrs,
		uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), flags)
	if r == 0 {
		return 0, fmt.Errorf("icon of %s: %w", name, errNoIconForThis)
	}
	return info.index, nil
}

// iconImage draws icon index of list i. The jumbo list keeps a small icon
// small, in its top left corner; such an icon comes from the 48 pixel list.
func iconImage(index int32, i int) (*image.NRGBA, error) {
	img, err := listIcon(index, iconLists[i].list)
	if err != nil || iconLists[i].list != shilJumbo || !onlyCorner(img, 48) {
		return img, err
	}
	return listIcon(index, iconLists[i-1].list)
}

// listIcon takes the icon out of one of the shell's image lists.
func listIcon(index int32, list int) (*image.NRGBA, error) {
	var images unsafe.Pointer
	hr, _, _ := procSHGetImageList.Call(uintptr(list), uintptr(unsafe.Pointer(&iidImageList)), uintptr(unsafe.Pointer(&images)))
	if err := hresult("image list", "", hr); err != nil {
		return nil, err
	}
	defer release(images)
	var icon windows.Handle
	if err := comCall("get the icon", images, vtGetIcon, uintptr(index), ildTransparent, uintptr(unsafe.Pointer(&icon))); err != nil {
		return nil, err
	}
	defer call(procDestroyIcon, uintptr(icon))
	return iconPixels(icon)
}

// onlyCorner says whether every visible pixel is in the top left n by n.
func onlyCorner(img *image.NRGBA, n int) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if (x >= n || y >= n) && img.NRGBAAt(x, y).A != 0 {
				return false
			}
		}
	}
	return true
}

// iconPixels reads an icon's colour and mask into an image with alpha. An
// icon without an alpha channel takes its transparency from the mask.
func iconPixels(icon windows.Handle) (*image.NRGBA, error) {
	var info iconInfo
	if r, _, err := procGetIconInfo.Call(uintptr(icon), uintptr(unsafe.Pointer(&info))); r == 0 {
		return nil, fmt.Errorf("icon info: %w", err)
	}
	defer call(procDeleteObject, uintptr(info.mask))
	if info.color == 0 {
		return nil, fmt.Errorf("a black and white icon: %w", errNoIconForThis)
	}
	defer call(procDeleteObject, uintptr(info.color))
	var bm bitmap
	if r, _, _ := procGetObject.Call(uintptr(info.color), unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil, fmt.Errorf("icon size: %w", errNoIconForThis)
	}
	w, h := int(bm.width), int(bm.height)
	color, err := bitmapBits(info.color, w, h)
	if err != nil {
		return nil, err
	}
	mask, err := bitmapBits(info.mask, w, h)
	if err != nil {
		return nil, err
	}
	return toNRGBA(color, mask, w, h), nil
}

// bitmapBits reads a bitmap as 32-bit BGRA rows, top row first. A bitmap
// without pixels has nothing to read.
func bitmapBits(bmp windows.Handle, w, h int) ([]byte, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("an icon of %d by %d pixels: %w", w, h, errNoIconForThis)
	}
	// A memory DC of its own, not the screen's, which other programs share
	// and which GetDC may not give on a busy desktop.
	dc, _, _ := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("a device context for the icon: %w", errNoIconForThis)
	}
	defer call(procDeleteDC, dc)
	head := bitmapInfoHeader{width: int32(w), height: -int32(h), planes: 1, bitCount: 32}
	head.size = uint32(unsafe.Sizeof(head))
	bits := make([]byte, w*h*4)
	// BITMAPINFO is the header and a colour table, which a 32-bit read does not use.
	var bi struct {
		head   bitmapInfoHeader
		colors [3]uint32
	}
	bi.head = head
	r, _, _ := procGetDIBits.Call(dc, uintptr(bmp), 0, uintptr(h), uintptr(unsafe.Pointer(&bits[0])),
		uintptr(unsafe.Pointer(&bi)), dibRGBColors)
	if r == 0 {
		return nil, fmt.Errorf("icon pixels: %w", errNoIconForThis)
	}
	return bits, nil
}

// toNRGBA turns BGRA rows into an image, with the mask for transparency
// when the colour has no alpha of its own.
func toNRGBA(color, mask []byte, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	hasAlpha := false
	for i := 3; i < len(color); i += 4 {
		if color[i] != 0 {
			hasAlpha = true
			break
		}
	}
	for i := 0; i < w*h; i++ {
		b, g, r, a := color[i*4], color[i*4+1], color[i*4+2], color[i*4+3]
		if !hasAlpha {
			a = 0
			if mask[i*4] == 0 {
				a = 255
			}
		}
		copy(img.Pix[i*4:], []byte{r, g, b, a})
	}
	return img
}

// call frees what a drawing call handed out; there is nothing to do when it fails.
func call(proc *windows.LazyProc, args ...uintptr) {
	_, _, _ = proc.Call(args...)
}
