package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ListenAddress      string
	DataFile           string
	ApprovalThreshold  int64
	AllowNegativeStock bool
}

func Load() (Config, error) {
	config := Config{ListenAddress: ":8080", DataFile: "data/inventoryflow.json", ApprovalThreshold: 25}
	if value := strings.TrimSpace(os.Getenv("INVENTORYFLOW_ADDR")); value != "" {
		config.ListenAddress = value
	}
	if value := strings.TrimSpace(os.Getenv("INVENTORYFLOW_DATA")); value != "" {
		config.DataFile = value
	}
	if value := strings.TrimSpace(os.Getenv("INVENTORYFLOW_APPROVAL_THRESHOLD")); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("parse approval threshold: %w", err)
		}
		config.ApprovalThreshold = parsed
	}
	if value := strings.TrimSpace(os.Getenv("INVENTORYFLOW_ALLOW_NEGATIVE")); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("parse allow negative: %w", err)
		}
		config.AllowNegativeStock = parsed
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.ListenAddress) == "" {
		return fmt.Errorf("listen address is required")
	}
	if strings.TrimSpace(c.DataFile) == "" {
		return fmt.Errorf("data file is required")
	}
	if c.ApprovalThreshold < 0 {
		return fmt.Errorf("approval threshold cannot be negative")
	}
	return nil
}
