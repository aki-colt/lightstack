package main

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
)

type progressHarness struct {
	progress
	sent  []wire.Command
	done  func(wire.Reply, error)
	exits int
	page  int64
}

func harness() *progressHarness {
	h := &progressHarness{}
	h.progress = progress{
		item: "item", epoch: 3, seq: 5,
		send:   func(c wire.Command, done func(wire.Reply, error)) { h.sent = append(h.sent, c); h.done = done },
		leave:  func() { h.exits++ },
		show:   func(c wire.Command, _ wire.Reply) { h.page = c.Position },
		status: func(error) {},
	}
	return h
}

func TestProgressCoalescesAndWaitsForFinalWrite(t *testing.T) {
	h := harness()
	h.save(9123)
	h.save(7023)
	h.save(0)
	h.back()
	if len(h.sent) != 1 || h.exits != 0 {
		t.Fatal(h.sent, h.exits)
	}
	h.done(wire.Reply{}, nil)
	want := wire.Command{Op: "save", Item: "item", Epoch: 3, Seq: 7, Position: 0}
	if len(h.sent) != 2 || !reflect.DeepEqual(h.sent[1], want) || h.exits != 0 {
		t.Fatal(h.sent, h.exits)
	}
	h.done(wire.Reply{}, nil)
	if h.exits != 1 {
		t.Fatal("lost back request")
	}
}

func TestReaderBackWaitsForPageAndSave(t *testing.T) {
	h := harness()
	h.requestPage(1)
	h.back()
	h.done(wire.Reply{}, nil)
	if len(h.sent) != 2 || h.page != 1 || h.sent[1].Op != "save" || h.sent[1].Position != 1 || h.exits != 0 {
		t.Fatal(h.sent, h.exits)
	}
	h.done(wire.Reply{}, nil)
	if h.exits != 1 {
		t.Fatal("did not return")
	}
}

func TestSeekDoesNotSaveTargetOrStalePosition(t *testing.T) {
	h := harness()
	now := time.Now()
	h.beginSeek(12000, 2000, now)
	h.save(12000)
	h.back()
	for _, s := range []struct {
		at    int64
		ready bool
	}{{12000, true}, {2000, false}, {2000, true}, {12000, true}, {2040, true}} {
		h.observe(s.at, s.ready, now.Add(time.Second))
		if len(h.sent) != 0 || h.exits != 0 {
			t.Fatal(h.sent, h.exits)
		}
	}
	h.observe(2071, true, now.Add(2*time.Second))
	if len(h.sent) != 1 || h.sent[0].Position != 2071 {
		t.Fatal(h.sent)
	}
	h.done(wire.Reply{}, nil)
	if h.exits != 1 {
		t.Fatal("back was lost during seek")
	}
}

func TestSeekTimeoutAllowsDiscard(t *testing.T) {
	h := harness()
	now := time.Now()
	h.beginSeek(10, 10010, now)
	h.back()
	h.observe(10, true, now.Add(time.Minute))
	if h.failed == nil || len(h.sent) != 0 || h.exits != 0 {
		t.Fatal("timeout silently saved or exited")
	}
	h.discard()
	if h.exits != 1 {
		t.Fatal("trapped on seek error")
	}
}

func TestSaveFailureRetryOrDiscard(t *testing.T) {
	for _, err := range []error{client.ErrConflict, errors.New("offline")} {
		h := harness()
		h.save(1)
		h.save(2)
		h.back()
		h.done(wire.Reply{}, err)
		if h.failed == nil || h.exits != 0 || len(h.sent) != 1 {
			t.Fatal("automatic retry or exit after failure")
		}
		h.retry()
		if errors.Is(err, client.ErrConflict) {
			if len(h.sent) != 1 {
				t.Fatal("retried stale claim")
			}
			h.discard()
		} else {
			if len(h.sent) != 2 || h.sent[1].Position != 2 || h.sent[1].Seq != 7 {
				t.Fatal(h.sent)
			}
			h.done(wire.Reply{}, nil)
		}
		if h.exits != 1 {
			t.Fatal("trapped on save failure")
		}
	}
}

func TestDiscardIgnoresLateCallbacks(t *testing.T) {
	h := harness()
	h.save(1)
	h.save(2)
	h.back()
	h.discard()
	h.done(wire.Reply{}, nil)
	if len(h.sent) != 1 || h.exits != 1 {
		t.Fatal("late callback after discard", h.sent, h.exits)
	}
}

func TestSeekWhileSavingKeepsReturnUntilLatestDecoderReading(t *testing.T) {
	h := harness()
	now := time.Now()
	h.save(1000)
	h.save(1400)
	h.beginSeek(1500, 11500, now)
	h.back()
	h.done(wire.Reply{}, nil)
	h.observe(11500, true, now)
	h.observe(11500, true, now.Add(66*time.Millisecond))
	if len(h.sent) != 1 || h.exits != 0 {
		t.Fatal("saved an unconfirmed seek", h.sent, h.exits)
	}
	h.observe(11540, true, now.Add(250*time.Millisecond))
	h.observe(11580, true, now.Add(320*time.Millisecond))
	if len(h.sent) != 2 || h.sent[1].Position != 11580 {
		t.Fatal(h.sent)
	}
	h.done(wire.Reply{}, nil)
	if h.exits != 1 {
		t.Fatal("did not return")
	}
}

func TestSeekWhileWindowsReportsBuffering(t *testing.T) {
	h := harness()
	now := time.Now()
	h.beginSeek(3217, 13217, now)
	for i, ms := range []int64{13419, 13495} {
		h.observe(ms, decoderReady("windows", true, true), now.Add(time.Duration(202+76*i)*time.Millisecond))
	}
	if len(h.sent) != 1 || h.sent[0].Position != 13495 {
		t.Fatal("advancing position ignored", h.sent)
	}
	if decoderReady("windows", false, true) || decoderReady("js", true, true) {
		t.Fatal("decoder still waiting")
	}
}
