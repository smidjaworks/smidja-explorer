package platform

import (
	"slices"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// What the runtime pack needs to know of the card (ADR 0047 §16), from
// NVML as GPUUsage reads it.
var (
	nvmlDriverVersion = nvmlDLL.NewProc("nvmlSystemGetDriverVersion")
	nvmlDeviceName    = nvmlDLL.NewProc("nvmlDeviceGetName")
	nvmlComputeCap    = nvmlDLL.NewProc("nvmlDeviceGetCudaComputeCapability")
)

// GPUInfo reads the first NVIDIA card NVML lists, and looks for the VC++
// runtime in the system folder.
func (native) GPUInfo() (contracts.GPUInfo, error) {
	info := contracts.GPUInfo{VCMissing: slices.Clone(contracts.VCRuntimeDLLs)}
	if dir, err := windows.GetSystemDirectory(); err == nil {
		info.VCMissing = vcMissing(dir)
	}
	gpuState.mu.Lock()
	defer gpuState.mu.Unlock()
	if !gpuState.nvml.open() || nvmlDriverVersion.Find() != nil {
		return info, nil
	}
	dev := gpuState.nvml.device
	info.Driver = nvmlText(func(buf *byte, n uintptr) uintptr {
		r, _, _ := nvmlDriverVersion.Call(uintptr(unsafe.Pointer(buf)), n)
		return r
	})
	info.Name = nvmlText(func(buf *byte, n uintptr) uintptr {
		r, _, _ := nvmlDeviceName.Call(dev, uintptr(unsafe.Pointer(buf)), n)
		return r
	})
	var major, minor int32
	if nvmlComputeCap.Find() == nil {
		r, _, _ := nvmlComputeCap.Call(dev, uintptr(unsafe.Pointer(&major)), uintptr(unsafe.Pointer(&minor)))
		if r == nvmlSuccess {
			info.ComputeMajor, info.ComputeMinor = int(major), int(minor)
		}
	}
	info.NVIDIA = info.Driver != ""
	return info, nil
}

// nvmlText is the text an NVML call writes into a buffer, "" when it fails.
func nvmlText(call func(buf *byte, n uintptr) uintptr) string {
	buf := make([]byte, 96)
	if call(&buf[0], uintptr(len(buf))) != nvmlSuccess {
		return ""
	}
	return windows.ByteSliceToString(buf)
}
