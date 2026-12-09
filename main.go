package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"

	"github.com/jessevdk/go-flags"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/webdevops/go-common/prometheus/collector"

	"github.com/webdevops/tankerkoenig-exporter/config"
	"github.com/webdevops/tankerkoenig-exporter/pkg/tankerkoenig_client"
)

const (
	author = "webdevops.io"
)

var (
	argparser *flags.Parser
	Opts      config.Opts

	TankerkoenigClient *tankerkoenig_client.Client

	// Git version information
	gitCommit = "<unknown>"
	gitTag    = "<unknown>"
	buildDate = "<unknown>"
)

func main() {
	initArgparser()
	initLogger()

	logger.Infof("starting tankerkoenig-exporter v%s (%s; %s; by %v at %v)", gitTag, gitCommit, runtime.Version(), author, buildDate)
	logger.Info(string(Opts.GetJson()))
	initSystem()

	logger.Info("init Tankerkoenig client")
	initTankerkoenig()

	logger.Info("starting metrics collection")
	initMetricCollector()

	logger.Info("starting http server", slog.String("bind", Opts.Server.Bind))
	startHTTPServer()
}

func initArgparser() {
	argparser = flags.NewParser(&Opts, flags.Default)
	_, err := argparser.Parse()

	// check if there is an parse error
	if err != nil {
		var flagsErr *flags.Error
		if ok := errors.As(err, &flagsErr); ok && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		} else {
			fmt.Println()
			argparser.WriteHelp(os.Stdout)
			os.Exit(1)
		}
	}
}

// Init and build Tankerkoenig client
func initTankerkoenig() {
	TankerkoenigClient = tankerkoenig_client.NewClient(logger, Opts.Tankerkoenig.ApiKey)
}

func initMetricCollector() {
	var collectorName string

	cacheTag := collector.BuildCacheTag(gitTag, Opts.Tankerkoenig)

	collectorName = "stations"
	if Opts.ScrapeTime.General.Seconds() > 0 {
		c := collector.New(collectorName, &MetricsCollectorStations{}, logger.Slog())
		c.SetScapeTime(Opts.ScrapeTime.General)
		if err := c.SetCache(Opts.GetCachePath("stations.json"), cacheTag); err != nil {
			panic(err)
		}
		if err := c.Start(); err != nil {
			logger.Panic(err.Error())
		}
	} else {
		logger.With(slog.String("collector", collectorName)).Infof("collector disabled")
	}
}

// start and handle prometheus handler
func startHTTPServer() {
	mux := http.NewServeMux()

	// healthz
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if _, err := fmt.Fprint(w, "Ok"); err != nil {
			logger.Error(err.Error())
		}
	})

	// readyz
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if _, err := fmt.Fprint(w, "Ok"); err != nil {
			logger.Error(err.Error())
		}
	})

	mux.Handle("/metrics", promhttp.Handler())

	srv := &http.Server{
		Addr:         Opts.Server.Bind,
		Handler:      mux,
		ReadTimeout:  Opts.Server.ReadTimeout,
		WriteTimeout: Opts.Server.WriteTimeout,
	}
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err.Error())
	}
}
