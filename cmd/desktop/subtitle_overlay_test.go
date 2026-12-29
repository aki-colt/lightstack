package main

import "testing"

func TestFitSubtitlesInsideVideo(t *testing.T) {
	if v := fitVideo(1000, 450, 640, 360); v != (subtitleViewport{100, 0, 800, 450}) {
		t.Fatal(v)
	}
	if v := fitVideo(800, 650, 640, 360); v != (subtitleViewport{0, 100, 800, 450}) {
		t.Fatal(v)
	}
}
