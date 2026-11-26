// Command cloud3 runs only the CLOUD-3 data path: MQTT telemetry ingress,
// durable TimescaleDB commit, post-commit ACK, and health endpoints.
//
// Everything else in the backend (Supabase/admin API, digital twins, control,
// media, websockets, metrics) is intentionally not wired here. The goal is a
// small, predictable server whose latency is dominated by the database commit
// that the gateway waits for, not by unrelated HTTP features.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"iot-platform/internal/config"
	"iot-platform/internal/database"
	"iot-platform/internal/mqttingress"
	"iot-platform/internal/telemetry"
)

type lateAdmitter struct {
	mu    sync.RWMutex
	inner mqttingress.Admitter
}

func (a *lateAdmitter) Admit(topic string, payload []byte, receivedAt time.Time, retained bool) mqttingress.AdmissionDecision {
	a.mu.RLock()
	inner := a.inner
	a.mu.RUnlock()
	if inner == nil {
		return mqttingress.AdmissionRejectedNotRunning
	}
	return inner.Admit(topic, payload, receivedAt, retained)
}

func (a *lateAdmitter) set(inner mqttingress.Admitter) {
	a.mu.Lock()
	a.inner = inner
	a.mu.Unlock()
}

type runtime struct {
	transport *mqttingress.Transport
	ingress   *mqttingress.Ingress
}

func compose(cfg config.Config, pool *pgxpool.Pool) (*runtime, error) {
	validator, err := telemetry.NewValidator(telemetry.Limits{
		MaxPayloadBytes:  cfg.Ingress.MaxPayloadBytes,
		MaxSamples:       cfg.Ingress.MaxSamplesPerMessage,
		MaxBatchDuration: cfg.Ingress.MaxBatchDuration,
		MaxFutureSkew:    cfg.Ingress.MaxFutureSkew,
	})
	if err != nil {
		return nil, fmt.Errorf("create telemetry validator: %w", err)
	}

	var repository telemetry.Repository
	var batchRepository telemetry.BatchRepository
	if cfg.Ingress.MicrobatchEnabled {
		batchRepository, err = telemetry.NewPostgresBatchRepository(pool, cfg.Ingress.DBTimeout, cfg.Ingress.MicrobatchMaxMessages)
		if err != nil {
			return nil, fmt.Errorf("create telemetry batch repository: %w", err)
		}
		var ok bool
		repository, ok = batchRepository.(telemetry.Repository)
		if !ok {
			return nil, errors.New("telemetry batch repository does not support baseline persistence")
		}
	} else {
		repository, err = telemetry.NewPostgresRepository(pool, cfg.Ingress.DBTimeout)
		if err != nil {
			return nil, fmt.Errorf("create telemetry repository: %w", err)
		}
	}

	admitter := &lateAdmitter{}
	transport, err := mqttingress.NewTransport(mqttingress.TransportOptions{
		BrokerURL:              cfg.Ingress.BrokerURL,
		ClientID:               cfg.Ingress.ClientID,
		Username:               cfg.Ingress.Username,
		Password:               cfg.Ingress.Password,
		CAFile:                 cfg.Ingress.CAFile,
		Filter:                 mqttingress.DefaultTelemetryFilter,
		ConnectTimeout:         cfg.Ingress.ConnectTimeout,
		SubscribeTimeout:       cfg.Ingress.SubscribeTimeout,
		PublishTimeout:         cfg.Ingress.PublishTimeout,
		ReconnectMaxInterval:   cfg.Ingress.ReconnectMaxInterval,
		MaxConcurrentPublishes: cfg.Ingress.WorkerCount,
	}, admitter)
	if err != nil {
		return nil, fmt.Errorf("create MQTT telemetry transport: %w", err)
	}

	options := mqttingress.Options{
		MetricsEnabled:       false,
		QueueCapacity:        cfg.Ingress.QueueCapacity,
		WorkerCount:          cfg.Ingress.WorkerCount,
		MaxPayloadBytes:      cfg.Ingress.MaxPayloadBytes,
		BufferedPayloadBytes: cfg.Ingress.BufferedPayloadBytes,
		Shaper: mqttingress.ShaperOptions{
			Enabled:       cfg.Ingress.ShaperEnabled,
			RatePerSecond: cfg.Ingress.ShaperRatePerSecond,
			Burst:         cfg.Ingress.ShaperBurst,
			MaxGateways:   cfg.Ingress.ShaperMaxGateways,
			IdleRetention: cfg.Ingress.ShaperIdleRetention,
		},
		PersistTimeout: cfg.Ingress.DBTimeout,
		PublishTimeout: cfg.Ingress.PublishTimeout,
		Microbatch: mqttingress.MicrobatchOptions{
			Enabled: cfg.Ingress.MicrobatchEnabled, MaxMessages: cfg.Ingress.MicrobatchMaxMessages,
			MaxRows: cfg.Ingress.MicrobatchMaxRows, MaxPayloadBytes: cfg.Ingress.MicrobatchMaxPayloadBytes,
			MaxWait: cfg.Ingress.MicrobatchMaxWait,
		},
		RAMDedup: mqttingress.DedupCacheOptions{
			Enabled: cfg.Ingress.RAMDedupEnabled, MaxEntries: int64(cfg.Ingress.RAMDedupMaxEntries), MaxBytes: cfg.Ingress.RAMDedupMaxBytes,
		},
	}
	var core *mqttingress.Ingress
	if cfg.Ingress.MicrobatchEnabled {
		core, err = mqttingress.New(options, validator, repository, transport, batchRepository)
	} else {
		core, err = mqttingress.New(options, validator, repository, transport)
	}
	if err != nil {
		return nil, fmt.Errorf("create telemetry ingress: %w", err)
	}
	admitter.set(core)
	return &runtime{transport: transport, ingress: core}, nil
}

func (r *runtime) start() error {
	if err := r.transport.Start(); err != nil {
		return err
	}
	if err := r.ingress.Start(); err != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = r.transport.Close(ctx)
		return err
	}
	return nil
}

func (r *runtime) drain(ctx context.Context) error {
	r.ingress.StopAdmission()
	r.transport.StopReconnect()
	drainErr := r.ingress.Drain(ctx)
	closeErr := r.transport.Close(ctx)
	return errors.Join(drainErr, closeErr)
}

func main() {
	if err := run(); err != nil {
		slog.Error("cloud3 server stopped", "error", err)
		os.Exit(1)
	}
}

// minimalLookup removes the Supabase/admin configuration requirement: the
// CLOUD-3 data path does not authenticate HTTP clients, so those values are
// supplied as inert defaults unless the operator overrides them.
func minimalLookup(key string) (string, bool) {
	if value, ok := os.LookupEnv(key); ok {
		return value, true
	}
	switch key {
	case "SUPABASE_JWT_ISSUER":
		return "http://localhost/auth/v1", true
	case "SUPABASE_JWT_AUDIENCE":
		return "authenticated", true
	case "SUPABASE_JWT_SECRET":
		return "cloud3-local-only-secret-32-characters", true
	}
	return "", false
}

func run() error {
	cfg, err := config.Load(minimalLookup)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	if !cfg.Ingress.Enabled {
		return errors.New("MQTT_INGRESS_ENABLED must be true for the CLOUD-3 server")
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(rootCtx, cfg.DatabaseURL, cfg.DatabaseMaxConns, cfg.DatabaseMinConns, cfg.DatabaseConnectTimeout)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	rt, err := compose(cfg, pool)
	if err != nil {
		return err
	}
	if err := rt.start(); err != nil {
		return fmt.Errorf("start telemetry ingress: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !rt.transport.Ready() {
			http.Error(w, "telemetry ingress transport is not connected", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.ServerPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      55 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("cloud3 server listening", "port", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-rootCtx.Done():
	case err := <-serverErr:
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = server.Shutdown(ctx)
	if err := rt.drain(ctx); err != nil {
		return fmt.Errorf("telemetry ingress shutdown: %w", err)
	}
	return nil
}
