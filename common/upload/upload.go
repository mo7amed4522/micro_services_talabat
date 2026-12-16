package upload

import (
	"context"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"

	"talabat/common/storage"
)

var allowedMIME = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
	"application/pdf": true,
}

type Limits struct {
	MaxBytes int64
}

func Validate(ownerID, fileName, contentType string, size int64, limits Limits) error {
	if strings.TrimSpace(ownerID) == "" {
		return fmt.Errorf("owner id is required")
	}
	if size < 0 || (limits.MaxBytes > 0 && size > limits.MaxBytes) {
		return fmt.Errorf("file exceeds configured size limit")
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !allowedMIME[mediaType] {
		return fmt.Errorf("unsupported mime type")
	}
	extension := strings.ToLower(filepath.Ext(fileName))
	if extension == "" {
		return fmt.Errorf("file extension is required")
	}
	return nil
}

func Put(ctx context.Context, store storage.Store, ownerID, fileName, contentType string, size int64, reader io.Reader) (*storage.Object, error) {
	if err := Validate(ownerID, fileName, contentType, size, Limits{MaxBytes: 100 << 20}); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s/%s", strings.Trim(ownerID, "/"), filepath.Base(fileName))
	return store.Put(ctx, key, contentType, reader)
}
