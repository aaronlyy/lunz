package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aaronlyy/lunz/internal/config"
)

func TestFromString(t *testing.T) {
	cfg := config.NewConfig()

	blob := `display = 1
	mode = 1
	resolution_x = 1920
	resolution_y = 1080
	url = "rtmp://stream.krotesq.com:8889/pc"`

	if err := cfg.FromString(blob); err != nil {
		t.Errorf("error decoding from string: %s", err)
	}
}

func TestFromPath(t *testing.T) {
	cfg := config.NewConfig()

	// write config to file
	blob := []byte(`display = 1
	mode = 1
	resolution_x = 1920
	resolution_y = 1080
	url = "rtmp://stream.krotesq.com:8889/pc"`)

	path := filepath.Join(os.TempDir(), "lunz.toml")
	if err := os.WriteFile(path, blob, 0644); err != nil {
		t.Errorf("error writing file: %s", err)
	}

	cfg.FromPath(path)
}
