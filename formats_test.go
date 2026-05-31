package main

import (
	"reflect"
	"testing"
)

func TestIsSupportedImageFormat(t *testing.T) {
	const pngFormat uint32 = 49161

	tests := []struct {
		name   string
		format uint32
		want   bool
	}{
		{name: "cf dib", format: cfDIB, want: true},
		{name: "cf dibv5", format: cfDIBV5, want: true},
		{name: "registered png", format: pngFormat, want: true},
		{name: "cf bitmap is future support", format: cfBitmap, want: false},
		{name: "unicode text", format: 13, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSupportedImageFormat(tt.format, pngFormat)
			if got != tt.want {
				t.Fatalf("isSupportedImageFormat(%d) = %v, want %v", tt.format, got, tt.want)
			}
		})
	}
}

func TestSelectImageFormats(t *testing.T) {
	const pngFormat uint32 = 49161

	formats := []uint32{13, cfDIB, cfDIB, pngFormat, cfBitmap, cfDIBV5}
	want := []uint32{cfDIB, pngFormat, cfDIBV5}

	got := selectImageFormats(formats, pngFormat)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("selectImageFormats() = %v, want %v", got, want)
	}
}

func TestPNGFormatZeroIsIgnored(t *testing.T) {
	if isSupportedImageFormat(0, 0) {
		t.Fatal("format 0 must not be treated as a PNG format")
	}
}
