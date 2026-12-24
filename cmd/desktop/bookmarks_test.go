package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"testing"
	"time"
)

func TestReaderTargets(t *testing.T) {
	if locationLabel("video", 72001) != "01:12" || locationLabel("comic", 0) != "第 1 页" || locationLabel("book", 1) != "第 2 页" {
		t.Fatal("incorrect location label")
	}
	q := &progress{}
	if !q.canMark() {
		t.Fatal("open view blocked")
	}
	q.seeking = &seekWait{}
	if q.canMark() {
		t.Fatal("unconfirmed video position")
	}
	q.seeking = nil
	q.returning = true
	if q.canMark() {
		t.Fatal("leaving view")
	}
}

func TestRefuseInvalidPicture(t *testing.T) {
	if _, err := pageBitmap(wire.Reply{Detail: wire.Detail{Picture: []byte("bad")}}); err == nil {
		t.Fatal("accepted invalid image")
	}
}

func TestComicAction(t *testing.T) {
	if label, action := mediaAction("comic"); label != "漫画" || action != "阅读" {
		t.Fatal(label, action)
	}
}

func TestStaleBookmarkCannotReplaceLaterNavigation(t *testing.T) {
	for _, video := range []bool{false, true} {
		h := harness()
		version := h.navigation
		if video {
			h.beginSeek(0, 10000, time.Now())
			h.seeking = nil
		} else {
			h.requestPage(2)
		}
		if h.mayJump(version) || !h.mayJump(h.navigation) {
			t.Fatal("old jump superseded navigation")
		}
	}
}
