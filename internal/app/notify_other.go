//go:build !darwin && !linux && !windows

package app

import (
	"context"
	"os"
	"time"
)

type directoryWatch struct{}

func newDirectoryWatch() *directoryWatch                          { return &directoryWatch{} }
func (*directoryWatch) add(*os.Root, string, os.FileInfo)         {}
func (*directoryWatch) wait(ctx context.Context, d time.Duration) { waitScan(ctx, d) }
