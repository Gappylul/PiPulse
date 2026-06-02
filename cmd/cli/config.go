package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	Host string `json:"host"`
}

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".pipulse.json"), nil
}

func saveHost(host string) error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}

	config := Config{Host: host}
	data, err := json.MarshalIndent(config, "", "	")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func loadHost() (string, error) {
	path, err := getConfigPath()
	if err != nil {
		return "", err
	}

	if _, err = os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var config Config
	if err = json.Unmarshal(data, &config); err != nil {
		return "", err
	}

	return config.Host, nil
}
