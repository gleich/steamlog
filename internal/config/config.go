package config

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
	"go.mattglei.ch/timber"
)

type Config struct {
	DeviceName string `toml:"device_name"`
	Endpoint   string `toml:"endpoint"`
}

func Read() (Config, error) {
	const filename = "steamlog.toml"
	bin, err := os.ReadFile(filename)
	if err != nil {
		return Config{}, fmt.Errorf("reading from file \"%s\": %w", filename, err)
	}

	var conf Config
	err = toml.Unmarshal(bin, &conf)
	if err != nil {
		return Config{}, fmt.Errorf("parsing toml from \"%s\": %w", filename, err)
	}
	timber.Done("loaded configuration from", filename)
	return conf, nil
}
