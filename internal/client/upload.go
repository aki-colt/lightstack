package client

import (
	"encoding/json"
	"errors"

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
		return r, errors.New("当前账号不能上传")
	case 400, 413:
		return r, errors.New("请检查文件格式、大小、目标目录和作品资料")
	case 409:
		return r, errors.New("存在同名文件或目录已变更。请改名或更换目录后重试，已有文件不会覆盖。")
	case 429:
		return r, errors.New("正在处理其他上传，请稍后重试")
	}
	return r, errors.New("入库结果尚未确认，请核对资料库或重试本次上传")
}
