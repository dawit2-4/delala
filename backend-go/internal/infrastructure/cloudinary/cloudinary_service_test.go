package cloudinary

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/infrastructure/config"
)

func TestStorage_LocalUploadAndDelete(t *testing.T) {
	dir := t.TempDir()
	storage := NewStorageService(config.CloudinaryConfig{}, dir, "")
	ctx := context.Background()

	url, err := storage.Upload(ctx, []byte("image-bytes"), ".png", "image/png")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(url, "/uploads/"))
	assert.True(t, storage.IsManagedURL(url))
	assert.False(t, storage.IsManagedURL("https://example.com/photo.png"))

	name := strings.TrimPrefix(url, "/uploads/")
	data, err := os.ReadFile(filepath.Join(dir, name))
	require.NoError(t, err)
	assert.Equal(t, "image-bytes", string(data))

	require.NoError(t, storage.Delete(ctx, url))
	_, err = os.Stat(filepath.Join(dir, name))
	assert.True(t, os.IsNotExist(err))

	// External URLs are ignored, traversal names never delete outside dir.
	require.NoError(t, storage.Delete(ctx, "https://example.com/photo.png"))
	require.NoError(t, storage.Delete(ctx, "/uploads/../secret"))
}

func TestStorage_PublicBaseURL(t *testing.T) {
	storage := NewStorageService(config.CloudinaryConfig{}, t.TempDir(), "https://api.example.com")
	url, err := storage.Upload(context.Background(), []byte("x"), ".jpg", "image/jpeg")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(url, "https://api.example.com/uploads/"))
	assert.True(t, storage.IsManagedURL(url))
}
