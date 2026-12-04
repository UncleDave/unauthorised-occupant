package main

import "unsafe"

type dibHeader struct {
	size                        uint32
	width, height               int32
	planes, bitCount            uint16
	compression, sizeImage      uint32
	xPixels, yPixels            int32
	colorsUsed, colorsImportant uint32
}

type iconInfo struct {
	icon, xHotspot, yHotspot uint32
	mask, color              uintptr
}

func (a *application) makeIcon() uintptr {
	metric, _, _ := pSysMetrics.Call(49) // SM_CXSMICON
	n := int(metric)
	if n < 16 || n > 64 {
		n = 16
	}
	// Explicit top-down 32-bit DIB: no guessing how a device-dependent
	// bitmap or the tray will interpret raw rows, polarity, or RGB order.
	bi := dibHeader{size: uint32(unsafe.Sizeof(dibHeader{})), width: int32(n), height: -int32(n), planes: 1, bitCount: 32}
	var bits unsafe.Pointer
	color, _, _ := pDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 {
		return 0
	}
	defer pDel.Call(color)
	if bits == nil {
		return 0
	}
	copy(unsafe.Slice((*uint32)(bits), n*n), trayBitmap(n))
	// The zeroed one-bit mask is a fallback. The color DIB carries the alpha.
	maskBits := make([]byte, ((n+15)/16)*2*n)
	mask, _, _ := pMaskBitmap.Call(uintptr(n), uintptr(n), 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	if mask == 0 {
		return 0
	}
	defer pDel.Call(mask)
	info := iconInfo{icon: 1, mask: mask, color: color}
	h, _, _ := pIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	return h
}
