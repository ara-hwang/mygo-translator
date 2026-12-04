//go:build windows

package core

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var (
	kernel32DLL              = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32DLL.NewProc("GlobalMemoryStatusEx")

	dxgiDLL                = windows.NewLazySystemDLL("dxgi.dll")
	procCreateDXGIFactory1 = dxgiDLL.NewProc("CreateDXGIFactory1")
)

// IID_IDXGIFactory1 = {770aae78-f26f-4dba-a829-253c83d1b387}
var iidIDXGIFactory1 = windows.GUID{
	Data1: 0x770aae78,
	Data2: 0xf26f,
	Data3: 0x4dba,
	Data4: [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87},
}

const (
	dxgiErrorNotFound   = 0x887A0002
	dxgiAdapterFlagSoft = 2
)

type dxgiAdapterDesc1 struct {
	Description           [128]uint16
	VendorID              uint32
	DeviceID              uint32
	SubSysID              uint32
	Revision              uint32
	DedicatedVideoMemory  uintptr
	DedicatedSystemMemory uintptr
	SharedSystemMemory    uintptr
	AdapterLuid           [2]uint32
	Flags                 uint32
	_                     uint32
}

type comObject struct {
	vtbl *[16]uintptr
}

func detectSystemSpecs(modelsDir string) SystemSpecs {
	freeDisk, diskOK := detectFreeDiskBytes(modelsDir)
	specs := SystemSpecs{
		TotalRAMBytes:    detectWindowsRAM(),
		FreeDiskBytes:    freeDisk,
		FreeDiskDetected: diskOK,
	}
	vram, name, ok := detectWindowsVRAM()
	specs.VRAMBytes = vram
	specs.GPUName = name
	specs.VRAMDetected = ok
	return specs
}

func detectWindowsRAM() uint64 {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if r == 0 {
		return 0
	}
	return st.TotalPhys
}

func detectFreeDiskBytes(dir string) (uint64, bool) {
	target := existingParentDir(dir)
	if target == "" {
		return 0, false
	}
	ptr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return 0, false
	}
	var freeAvail, totalBytes, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(ptr, &freeAvail, &totalBytes, &totalFree); err != nil {
		return 0, false
	}
	return freeAvail, true
}

func detectWindowsVRAM() (uint64, string, bool) {
	if err := procCreateDXGIFactory1.Find(); err != nil {
		return 0, "", false
	}
	var factory *comObject
	hr, _, _ := procCreateDXGIFactory1.Call(
		uintptr(unsafe.Pointer(&iidIDXGIFactory1)),
		uintptr(unsafe.Pointer(&factory)),
	)
	if hr != 0 || factory == nil {
		return 0, "", false
	}
	defer syscall.SyscallN(factory.vtbl[2], uintptr(unsafe.Pointer(factory)))

	var maxVRAM uint64
	var gpuName string
	for i := uintptr(0); i < 32; i++ {
		var adapter *comObject
		// IDXGIFactory1::EnumAdapters1 is at vtable index 12.
		hr, _, _ := syscall.SyscallN(
			factory.vtbl[12],
			uintptr(unsafe.Pointer(factory)),
			i,
			uintptr(unsafe.Pointer(&adapter)),
		)
		if uint32(hr) == dxgiErrorNotFound || hr != 0 || adapter == nil {
			break
		}
		var desc dxgiAdapterDesc1
		// IDXGIAdapter1::GetDesc1 is at vtable index 10.
		hrDesc, _, _ := syscall.SyscallN(
			adapter.vtbl[10],
			uintptr(unsafe.Pointer(adapter)),
			uintptr(unsafe.Pointer(&desc)),
		)
		// IUnknown::Release is at vtable index 2.
		syscall.SyscallN(adapter.vtbl[2], uintptr(unsafe.Pointer(adapter)))
		if hrDesc != 0 {
			continue
		}
		if desc.Flags&dxgiAdapterFlagSoft != 0 {
			continue
		}
		vram := uint64(desc.DedicatedVideoMemory)
		if vram > maxVRAM {
			maxVRAM = vram
			gpuName = strings.TrimSpace(windows.UTF16ToString(desc.Description[:]))
		}
	}
	return maxVRAM, gpuName, true
}
