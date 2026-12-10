package clientcmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type credentials struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}

func credentialsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate the CLI config directory: %w", err)
	}
	return filepath.Join(configDir, "axernel", "credentials.json"), nil
}

func loadCredentials() (credentials, error) {
	path, err := credentialsPath()
	if err != nil {
		return credentials{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return credentials{}, nil
	}
	if err != nil {
		return credentials{}, fmt.Errorf("read CLI credentials: %w", err)
	}
	var saved credentials
	if err := json.Unmarshal(data, &saved); err != nil {
		return credentials{}, fmt.Errorf("decode CLI credentials: %w", err)
	}
	return saved, nil
}

func saveCredentials(saved credentials) error {
	path, err := credentialsPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create the CLI config directory: %w", err)
	}
	file, err := os.CreateTemp(dir, ".credentials-*")
	if err != nil {
		return fmt.Errorf("create temporary CLI credentials: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()

	writeErr := json.NewEncoder(file).Encode(saved)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write CLI credentials: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("save CLI credentials: %w", err)
	}
	return nil
}
