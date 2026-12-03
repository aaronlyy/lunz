package config

import "github.com/BurntSushi/toml"

// type that holds mode
type Mode int

const (
	ModeScreenhot Mode = iota
	ModeVideo
)

// struct with all needed config fields
type Config struct {
	Display     int    `toml:"display"`
	Mode        Mode   `toml:"mode"`
	ResolutionX int    `toml:"resolution_x"`
	ResolutionY int    `toml:"resolution_y"`
	URL         string `toml:"url"`
}

func NewConfig() Config {
	return Config{}
}

func (c *Config) FromPath(p string) error {
	_, err := toml.DecodeFile(p, c)
	return err
}

func (c *Config) FromString(s string) error {
	_, err := toml.Decode(s, c)
	return err
}
