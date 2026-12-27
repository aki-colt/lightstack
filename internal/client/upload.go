package client

import (
	"encoding/json"
	"github.com/aki-colt/lightstack/internal/locale"

	"github.com/aki-colt/lightstack/internal/wire"
)

func UploadReply(status int, data []byte) (wire.Reply, error) {
	var r wire.Reply
	switch status {
	case 200:
		if json.Unmarshal(data, &r) == nil && r.Imported != nil && r.Imported.ID != "" {
			return r, nil
		}
	case 401:
		return r, ErrLogin
	case 403:
		return r, locale.Error("client.thisAccountCanTUpload")
	case 400, 413:
		return r, locale.Error("client.checkFileFormatSizeDestinationAnd")
	case 409:
		return r, locale.Error("client.nameConflictOrFolderChangedRename")
	case 429:
		return r, locale.Error("client.anotherUploadIsRunningPleaseRetry")
	}
	return r, locale.Error("client.importUnconfirmedCheckYourLibraryOr")
}
