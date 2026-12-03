package config_test

import (
	"log"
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

	log.Printf("Config decoded:\nDisplay: %d\nMode: %d\nResolution: %dx%d\nURL: %s", cfg.Display, cfg.Mode, cfg.ResolutionX, cfg.ResolutionY, cfg.URL)
}
