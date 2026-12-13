package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/jessevdk/go-flags"
	"github.com/mmcloughlin/geohash"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/webdevops/go-common/prometheus/collector"

	"github.com/webdevops/tankerkoenig-exporter/config"
	"github.com/webdevops/tankerkoenig-exporter/pkg/tankerkoenig_client"
)

const (
	author = "webdevops.io"

	UserAgent = "tankerkoenig-exporter/"
)

var (
	argparser *flags.Parser
	Opts      config.Opts

	TankerkoenigClient *tankerkoenig_client.Client

	locations []MetricsCollectorStationLocations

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
	logger.Info("set locations", slog.Any("locations", locations))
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

	printError := func(err error) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err.Error())
		}
		fmt.Println()
		argparser.WriteHelp(os.Stdout)
		os.Exit(1)
	}

	// check if there is an parse error
	if err != nil {
		var flagsErr *flags.Error
		if ok := errors.As(err, &flagsErr); ok && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		} else {
			printError(nil)
		}
	}

	for _, val := range Opts.Tankerkoenig.Locations {
		var err error
		var radius = Opts.Tankerkoenig.Radius
		val = strings.TrimSpace(val)

		// Detect radius
		if strings.Contains(val, "@") {
			parts := strings.Split(val, "@")
			val = parts[0]
			radius, err = strconv.ParseFloat(parts[1], 64)
			if err != nil {
				printError(fmt.Errorf(`ERROR: locations must either be in format "long,lat@radius" or "geohash@radius", got: "%s" (cannot parse radius)`, val))
			}
		}

		// detect coordinates
		parts := strings.Split(val, ",")
		switch len(parts) {
		case 2:
			// lat,long version
			locations = append(locations, MetricsCollectorStationLocations{
				Latitude:  strings.TrimSpace(parts[0]),
				Longitude: strings.TrimSpace(parts[1]),
				Radius:    radius,
			})
		case 1:
			// geohash version
			lat, lng := geohash.Decode(strings.TrimSpace(parts[0]))
			locations = append(locations, MetricsCollectorStationLocations{
				Latitude:  strconv.FormatFloat(lat, 'f', -1, 64),
				Longitude: strconv.FormatFloat(lng, 'f', -1, 64),
				Radius:    radius,
			})
		default:
			printError(fmt.Errorf(`ERROR: locations must either be in format "lat,long", "lat,long@radius", "geohash" or "geohash@radius", got: "%s"`, val))
		}
	}

	if len(locations) == 0 {
		printError(fmt.Errorf(`ERROR: at least one location must be set`))
	}
}

// Init and build Tankerkoenig client
func initTankerkoenig() {
	TankerkoenigClient = tankerkoenig_client.NewClient(logger, Opts.Tankerkoenig.ApiKey)
	TankerkoenigClient.SetUserAgent(UserAgent + gitTag)
}

func initMetricCollector() {
	var collectorName string

	cacheTag := collector.BuildCacheTag(gitTag, Opts.Tankerkoenig)

	collectorName = "stations"
	if Opts.ScrapeTime.General.Seconds() > 0 {
		c := collector.New(collectorName, &MetricsCollectorStations{Locations: locations}, logger.Slog())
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
