package config

import "testing"

// validConfigValues is the minimal environment the trimmed loader needs;
// mapLookup adapts a plain map to LookupFunc for the ingress tests.
func validConfigValues() map[string]string {
	return map[string]string{
		"DATABASE_URL": "postgres://user:pass@db:5432/iot",
	}
}

func mapLookup(values map[string]string) LookupFunc {
	return func(k string) (string, bool) { v, ok := values[k]; return v, ok }
}

// Paper-fork loader contract: DATABASE_URL is required, the ingress block
// parses independently of every removed subsystem, and the telemetry sample
// cap is env-driven (the paper stack raises it above the old 1000 default).
func TestLoadPaperRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(func(string) (string, bool) { return "", false }); err == nil {
		t.Fatal("Load() error = nil, want missing DATABASE_URL error")
	}
}

func TestLoadPaperIngressAndSampleCap(t *testing.T) {
	values := map[string]string{
		"DATABASE_URL":                      "postgres://user:pass@db:5432/iot",
		"MQTT_INGRESS_ENABLED":              "true",
		"MQTT_BROKER_URL":                   "ssl://mosquitto:8883",
		"MQTT_CLIENT_ID":                    "backend-paper",
		"MQTT_USERNAME":                     "backend",
		"MQTT_PASSWORD":                     "test-only-paper-password",
		"MQTT_TLS_CA_FILE":                  "/mosquitto/config/certs/ca.crt",
		"TELEMETRY_MAX_SAMPLES_PER_MESSAGE": "16384",
	}
	cfg, err := Load(func(k string) (string, bool) { v, ok := values[k]; return v, ok })
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Ingress.Enabled {
		t.Fatal("Ingress.Enabled = false, want true")
	}
	if cfg.Ingress.MaxSamplesPerMessage != 16384 {
		t.Fatalf("MaxSamplesPerMessage = %d, want 16384", cfg.Ingress.MaxSamplesPerMessage)
	}
	if cfg.ServerPort != 8080 {
		t.Fatalf("ServerPort = %d, want default 8080", cfg.ServerPort)
	}
}
