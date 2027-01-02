package main

import (
	"path"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/paths"
)

const maxUploadFiles = 512

var uploadExtensions = []string{"mp4", "webm", "mkv", "mov", "m4v", "mp3", "flac", "wav", "m4a", "aac", "ogg", "oga", "opus", "txt", "epub", "cbz", "jpeg", "jpg", "png", "gif", "webp"}

func uploadMediaFile(name string) bool {
	return !paths.Temporary(name) && slices.Contains(uploadExtensions, strings.TrimPrefix(strings.ToLower(path.Ext(name)), "."))
}

func (x *screen) batchAllowed() bool {
	return x.data.CanManageFolders && len(x.data.DiskRoots) > 0
}

func (x *screen) diskTarget(dir string) bool {
	return slices.ContainsFunc(x.data.DiskRoots, func(root string) bool { return dir == root || strings.HasPrefix(dir, root+"/") })
}

func temporaryUploadPath(dir string) bool {
	for name := range strings.SplitSeq(dir, "/") {
		if paths.Temporary(name) {
			return true
		}
	}
	return false
}
