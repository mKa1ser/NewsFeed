package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Config is the content of sources.yaml.
type Config struct {
	Sources []Source `yaml:"sources"`
}

// Source is one feed listed in sources.yaml.
type Source struct {
	Name     string `yaml:"name"`
	URL      string `yaml:"url"`
	Category string `yaml:"category"`
}

// loadConfig reads and checks the config file.
func loadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	var config Config
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := config.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return config, nil
}

// validate reports all problems at once, not only the first.
func (c Config) validate() error {
	if len(c.Sources) == 0 {
		return errors.New("no sources listed")
	}

	var problems []error
	for i, s := range c.Sources {
		if strings.TrimSpace(s.Name) == "" {
			problems = append(problems, fmt.Errorf("source %d: name is missing", i+1))
			continue
		}

		u, err := url.Parse(s.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			problems = append(problems, fmt.Errorf("source %q: url must be a full http or https address", s.Name))
		}
	}
	return errors.Join(problems...)
}
