package io

import "testing"

func TestFramebufferPresentsCopy(t *testing.T) {
	frames := make(chan Frame, 1)
	framebuffer := NewFramebufferAdapter(frames)
	if err := framebuffer.Write(3, 2); err != nil {
		t.Fatal(err)
	}
	framebuffer.Present()
	frame := <-frames
	if frame.Sequence != 1 || frame.Width != FramebufferWidth || frame.Pixels[3] != 2 {
		t.Fatalf("unexpected frame: %+v", frame)
	}
	if err := framebuffer.Write(3, 1); err != nil {
		t.Fatal(err)
	}
	if frame.Pixels[3] != 2 {
		t.Fatal("presented frame changed after the next write")
	}
}
