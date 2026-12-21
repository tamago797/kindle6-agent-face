package server

import (
	"image"
	"testing"
)

func TestRotateGray(t *testing.T) {
	// 2x3: rows [1 2] [3 4] [5 6]
	img := image.NewGray(image.Rect(0, 0, 2, 3))
	copy(img.Pix, []byte{1, 2, 3, 4, 5, 6})
	r90 := rotateGray(img, 90) // CW: [5 3 1] [6 4 2]
	if r90.Bounds().Dx() != 3 || r90.Bounds().Dy() != 2 {
		t.Fatalf("90 dims %v", r90.Bounds())
	}
	want90 := []byte{5, 3, 1, 6, 4, 2}
	for i, v := range want90 {
		if r90.Pix[i] != v {
			t.Fatalf("90 pix %v want %v", r90.Pix, want90)
		}
	}
	r180 := rotateGray(img, 180)
	want180 := []byte{6, 5, 4, 3, 2, 1}
	for i, v := range want180 {
		if r180.Pix[i] != v {
			t.Fatalf("180 pix %v want %v", r180.Pix, want180)
		}
	}
	r360 := rotateGray(rotateGray(rotateGray(rotateGray(img, 90), 90), 90), 90)
	for i, v := range img.Pix {
		if r360.Pix[i] != v {
			t.Fatalf("4x90 should be identity: %v", r360.Pix)
		}
	}
}
