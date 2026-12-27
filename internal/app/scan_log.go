package app

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/aki-colt/lightstack/internal/media"
)

var scanSequence atomic.Uint64

// Emit only bounded operational fields. Paths, user labels and raw OS errors
// must never enter service logs.
type scanLog struct {
	log      *slog.Logger
	start    time.Time
	problems atomic.Int64
}

func startScanLog(logger *slog.Logger, auto bool) *scanLog {
	if logger == nil {
		return nil
	}
	s := &scanLog{start: time.Now(), log: logger.With("scan_id", scanSequence.Add(1), "automatic", auto)}
	s.log.Info("scan.start", "elapsed_ms", 0)
	return s
}
func (s *scanLog) finish(err error) {
	if s == nil {
		return
	}
	failed := s.problems.Load()
	level := slog.LevelInfo
	if failed > 0 || err != nil {
		level = slog.LevelWarn
	}
	s.log.Log(context.Background(), level, "scan.finish", "elapsed_ms", time.Since(s.start).Milliseconds(), "problem_roots", failed, "failed", err != nil, "cancelled", errors.Is(err, context.Canceled))
}

type rootLog struct {
	round          *scanLog
	key, stage     string
	start          time.Time
	restore, write time.Duration
	rows           int
}

func (r *rootLog) record(msg string, s media.RefreshStats, err error) {
	if r.round == nil {
		return
	}
	level := slog.LevelInfo
	if err != nil || s.Errors > 0 {
		level = slog.LevelWarn
		if msg == "scan.root" {
			r.round.problems.Add(1)
		}
	}
	r.round.log.Log(context.Background(), level, msg, "root_id", r.key,
		"elapsed_ms", time.Since(r.start).Milliseconds(), "stage", r.stage, "failed", err != nil,
		"visited", s.Visited, "inspected", s.Indexed, "reused", s.Reused, "ignored", s.Ignored, "links", s.Links, "pending", s.Pending, "errors", s.Errors,
		"read_bytes", s.ReadBytes, "video_probe_bytes", s.VideoProbeBytes,
		"legacy_videos", s.LegacyVideos, "video_hashes", s.VideoHashes, "video_hash_bytes", s.VideoHashBytes, "video_hash_ms", s.VideoHashTime.Milliseconds(),
		"receipt_ms", r.restore.Milliseconds(), "db_ms", r.write.Milliseconds(), "db_rows", r.rows)
}
