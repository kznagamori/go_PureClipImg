package main

const (
	cfBitmap = 2
	cfDIB    = 8
	cfDIBV5  = 17
)

func isSupportedImageFormat(format uint32, pngFormat uint32) bool {
	if format == cfDIB || format == cfDIBV5 {
		return true
	}
	return pngFormat != 0 && format == pngFormat
}

func selectImageFormats(formats []uint32, pngFormat uint32) []uint32 {
	selected := make([]uint32, 0, len(formats))
	seen := make(map[uint32]struct{}, len(formats))
	for _, format := range formats {
		if _, ok := seen[format]; ok {
			continue
		}
		if !isSupportedImageFormat(format, pngFormat) {
			continue
		}
		seen[format] = struct{}{}
		selected = append(selected, format)
	}
	return selected
}
