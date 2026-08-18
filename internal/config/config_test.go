package config

import "testing"

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("INVENTORYFLOW_ADDR", "127.0.0.1:9090")
	t.Setenv("INVENTORYFLOW_DATA", "tmp/state.json")
	t.Setenv("INVENTORYFLOW_APPROVAL_THRESHOLD", "12")
	t.Setenv("INVENTORYFLOW_ALLOW_NEGATIVE", "true")
	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.ListenAddress != "127.0.0.1:9090" || config.ApprovalThreshold != 12 || !config.AllowNegativeStock {
		t.Fatalf("config=%+v", config)
	}
}
