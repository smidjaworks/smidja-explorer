//go:build windows

package windows

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// A value read from a VARIANT is a copy, and what the VARIANT held is freed.
func TestAVariantsValueIsReadAndFreed(t *testing.T) {
	text := ole.SysAllocStringLen("a name")
	v := ole.NewVariant(ole.VT_BSTR, int64(uintptr(unsafe.Pointer(text))))
	if got := valueOf(&v); got != "a name" {
		t.Errorf("read %v", got)
	}
	if v.VT != ole.VT_EMPTY {
		t.Errorf("the VARIANT still holds a value of type %d", v.VT)
	}
	text = ole.SysAllocStringLen("no object")
	v = ole.NewVariant(ole.VT_BSTR, int64(uintptr(unsafe.Pointer(text))))
	if dispatchOf(&v) != nil || v.VT != ole.VT_EMPTY {
		t.Errorf("a text taken for an object, or kept: type %d", v.VT)
	}
}

// property reads a shell item's text whole, and again after the first was
// freed.
func TestAShellItemsPropertyIsReadWhole(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a picture.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var names [2]string
	err := onShellThread(func() error {
		unknown, err := oleutil.CreateObject("Shell.Application")
		if err != nil {
			return err
		}
		defer unknown.Release()
		shell, err := unknown.QueryInterface(ole.IID_IDispatch)
		if err != nil {
			return err
		}
		defer shell.Release()
		v, err := oleutil.CallMethod(shell, "NameSpace", dir)
		if err != nil {
			return err
		}
		folder := dispatchOf(v)
		defer folder.Release()
		if v, err = oleutil.CallMethod(folder, "ParseName", "a picture.txt"); err != nil {
			return err
		}
		item := dispatchOf(v)
		defer item.Release()
		for i := range names {
			names[i] = property(item, "System.FileName")
		}
		return nil
	})
	if err != nil || names != [2]string{"a picture.txt", "a picture.txt"} {
		t.Errorf("read %q, %v", names, err)
	}
}
