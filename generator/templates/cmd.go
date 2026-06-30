package templates

import "fmt"

// CmdMainTemplate generates the main.go file for the cmd directory
func CmdMainTemplate(d *Data) string {
	imports := ""
	if d.DBDriver != "" && d.DBDriver != "none" {
		imports += fmt.Sprintf("\t_ \"github.com/ncobase/ncore/data/%s\"\n", d.DBDriver)
	}
	if d.UseRedis {
		imports += "\t_ \"github.com/ncobase/ncore/data/redis\"\n"
	}
	if d.UseElastic {
		imports += "\t_ \"github.com/ncobase/ncore/data/elasticsearch\"\n"
	}
	if d.UseOpenSearch {
		imports += "\t_ \"github.com/ncobase/ncore/data/opensearch\"\n"
	}
	if d.UseMeili {
		imports += "\t_ \"github.com/ncobase/ncore/data/meilisearch\"\n"
	}
	if d.UseKafka {
		imports += "\t_ \"github.com/ncobase/ncore/data/kafka\"\n"
	}
	if d.UseRabbitMQ {
		imports += "\t_ \"github.com/ncobase/ncore/data/rabbitmq\"\n"
	}
	if d.UseS3Storage {
		imports += "\t_ \"github.com/ncobase/ncore/oss/s3\"\n"
	}
	if d.UseMinio {
		imports += "\t_ \"github.com/ncobase/ncore/oss/minio\"\n"
	}
	if d.UseAliyun {
		imports += "\t_ \"github.com/ncobase/ncore/oss/aliyun\"\n"
	}

	tracingImport := ""
	initTracerCall := ""
	tracerFunc := ""
	if d.WithTracing {
		tracingImport = "\t\"github.com/ncobase/ncore/logging/tracing\"\n"
		initTracerCall = "\n\tinitTracer(conf, appName)\n"
		tracerFunc = `
// initTracer initializes OpenTelemetry tracing.
func initTracer(conf *config.Config, appName string) {
	if conf.Tracing != nil && conf.Tracing.Endpoint != "" {
		err := tracing.NewTracer(&tracing.TracerOption{
			URL:                conf.Tracing.Endpoint,
			Name:               appName,
			Version:            version.Version,
			Branch:             version.Branch,
			Revision:           version.Revision,
			Environment:        conf.Environment,
			SamplingRate:       conf.Tracing.SamplingRate,
			MaxAttributes:      conf.Tracing.MaxAttributes,
			MaxAttributeLength: conf.Tracing.MaxAttributeLength,
			MaxEventsPerSpan:   conf.Tracing.MaxEventsPerSpan,
			MaxLinksPerSpan:    conf.Tracing.MaxLinksPerSpan,
			MaxQueueSize:       conf.Tracing.MaxQueueSize,
			BatchTimeout:       conf.Tracing.BatchTimeout,
			ExportTimeout:      conf.Tracing.ExportTimeout,
			MaxExportBatchSize: conf.Tracing.MaxExportBatchSize,
			TLSEnabled:         conf.Tracing.TLSEnabled,
			InsecureSkipVerify: conf.Tracing.InsecureSkipVerify,
			TLSCertFile:        conf.Tracing.TLSCertFile,
			TLSKeyFile:         conf.Tracing.TLSKeyFile,
			TLSCAFile:          conf.Tracing.TLSCAFile,
			Headers:            conf.Tracing.Headers,
		})
		if err != nil {
			logger.Errorf(context.Background(), "tracer.Init: %s", err)
		}
	}
}
`
	}

	return fmt.Sprintf(`package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"%s/internal/server"
	"%s/internal/version"

	"github.com/ncobase/ncore/config"
	"github.com/ncobase/ncore/logging/logger"
%s
%s)

const (
	shutdownTimeout = 3 * time.Second // service shutdown timeout
)

func main() {
	flag.Parse()
	version.Flags()

	conf := loadConfig()
	logger.SetVersion(version.GetVersionInfo().Version)

	appName := strings.ToLower(conf.AppName)
%s

	cleanupLogger := initializeLogger(conf)
	defer cleanupLogger()

	logger.Infof(context.Background(), "Starting %%s", appName)

	if err := runServer(conf); err != nil {
		logger.Fatalf(context.Background(), "Server error: %%v", err)
	}
}

// runServer creates and runs HTTP server
func runServer(conf *config.Config) error {
	// create server
	s, err := server.New(conf)
	if err != nil {
		return fmt.Errorf("failed to create server: %%w", err)
	}
	defer s.Cleanup()

	// create listener
	listener, err := createListener(conf)
	if err != nil {
		return fmt.Errorf("failed to create listener: %%w", err)
	}

	defer func(listener net.Listener) {
		_ = listener.Close()
	}(listener)

	// create server instance
	srvInstance := &http.Server{
		Addr:    fmt.Sprintf("%%s:%%d", conf.Host, conf.Port),
		Handler: s.Handler(),
	}

	// create error channel
	errChan := make(chan error, 1)

	// start server
	go func() {
		logger.Infof(context.Background(), "Listening and serving HTTP on: %%s", srvInstance.Addr)
		if err := srvInstance.Serve(listener); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				errChan <- err
				logger.Errorf(context.Background(), "Listen error: %%s", err)
			} else {
				logger.Infof(context.Background(), "Server closed")
			}
		}
	}()

	return gracefulShutdown(srvInstance, errChan)
}

// createListener creates network listener
func createListener(conf *config.Config) (net.Listener, error) {
	addr := fmt.Sprintf("%%s:%%d", conf.Host, conf.Port)
	if conf.Port == 0 {
		addr = fmt.Sprintf("%%s:0", conf.Host)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		// If port is in use, try to find a random available port
		if strings.Contains(err.Error(), "address already in use") && conf.Port != 0 {
			// Try with port 0 to let system assign a random port
			originalPort := conf.Port
			tmpAddr := fmt.Sprintf("%%s:0", conf.Host)
			listener, err = net.Listen("tcp", tmpAddr)
			if err != nil {
				return nil, fmt.Errorf("error starting server with random port: %%w", err)
			}
			// Update config with the new port
			conf.Port = listener.Addr().(*net.TCPAddr).Port
			logger.Infof(context.Background(), "Port %%d was in use, switched to port %%d", originalPort, conf.Port)
			return listener, nil
		}
		return nil, fmt.Errorf("error starting server: %%w", err)
	}

	// update port if dynamically allocated
	if conf.Port == 0 {
		conf.Port = listener.Addr().(*net.TCPAddr).Port
	}

	return listener, nil
}

// loadConfig loads the application configuration
func loadConfig() *config.Config {
	conf, err := config.Init()
	if err != nil {
		logger.Fatalf(context.Background(), "[Config] Initialization error: %%+v", err)
	}
	return conf
}
%s

// initializeLogger initializes the logger
func initializeLogger(conf *config.Config) func() {
	l, err := logger.New(conf.Logger)
	if err != nil {
		logger.Fatalf(context.Background(), "[Logger] Initialization error: %%+v", err)
	}
	return l
}

// gracefulShutdown gracefully shuts down the server
func gracefulShutdown(srv *http.Server, errChan chan error) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return fmt.Errorf("server error: %%w", err)

	case <-quit:
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		// Execute shutdown logic
		if err := srv.Shutdown(ctx); err != nil {
			logger.Errorf(context.Background(), "Shutdown error: %%v", err)
			return fmt.Errorf("shutdown error: %%w", err)
		}

		// wait for server to shutdown
		<-ctx.Done()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			logger.Debugf(context.Background(), "Shutdown timed out after %%s", shutdownTimeout)
		} else {
			logger.Debugf(context.Background(), "Shutdown completed within %%s", shutdownTimeout)
		}

		return nil
	}
}
`, d.PackagePath, d.PackagePath, tracingImport, imports, initTracerCall, tracerFunc)
}
