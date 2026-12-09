# Tankerkoenig Exporter

[![license](https://img.shields.io/github/license/webdevops/tankerkoenig-exporter.svg)](https://github.com/webdevops/tankerkoenig-exporter/blob/master/LICENSE)
[![DockerHub](https://img.shields.io/badge/DockerHub-webdevops%2Ftankerkoenig--exporter-blue)](https://hub.docker.com/r/webdevops/tankerkoenig-exporter/)
[![Quay.io](https://img.shields.io/badge/Quay.io-webdevops%2Ftankerkoenig--exporter-blue)](https://quay.io/repository/webdevops/tankerkoenig-exporter)

Prometheus exporter for [Tankerkoenig](https://creativecommons.tankerkoenig.de/) stations

## Configuration

```
Usage:
  tankerkoenig-exporter [OPTIONS]

Application Options:
      --log.level=[trace|debug|info|warning|error] Log level (default: info) [$LOG_LEVEL]
      --log.format=[logfmt|json]                   Log format (default: logfmt) [$LOG_FORMAT]
      --log.source=[|short|file|full]              Show source for every log message (useful for debugging and bug reports) [$LOG_SOURCE]
      --log.color=[|auto|yes|no]                   Enable color for logs [$LOG_COLOR]
      --log.time                                   Show log time [$LOG_TIME]
      --tankerkoenig.apikey=                       Tankerkoenig API key [$TANKERKOENIG_APIKEY]
      --tankerkoenig.lat=                          Tankerkoenig latitute [$TANKERKOENIG_LAT]
      --tankerkoenig.lng=                          Tankerkoenig longitude [$TANKERKOENIG_LNG]
      --tankerkoenig.rad=                          Tankerkoenig radius (default: 10) [$TANKERKOENIG_RAD]
      --server.bind=                               Server address (default: :8080) [$SERVER_BIND]
      --server.timeout.read=                       Server read timeout (default: 5s) [$SERVER_TIMEOUT_READ]
      --server.timeout.write=                      Server write timeout (default: 10s) [$SERVER_TIMEOUT_WRITE]
      --cache.path=                                Cache path (to folder, file://path... or
                                                   azblob://storageaccount.blob.core.windows.net/containername or
                                                   k8scm://{namespace}/{configmap}}) [$CACHE_PATH]
      --scrape.time=                               Scrape time (time.duration) (default: 15m) [$SCRAPE_TIME]

Help Options:
  -h, --help                                       Show this help message

```

Request [API Key from Tankerkoenig](https://onboarding.tankerkoenig.de/), set lat, lng, radius and the exporter will do the rest.
Keep the scrape as long as possible, Tankerkoenig has a very strict rate limit.

This exporter tries to use as less api requests as possible and offers caching for restarts.

## Metrics

| Metric                                           | Description                                                       |
|--------------------------------------------------|-------------------------------------------------------------------|
| `tk_station_details`                             | Station details as labels (info metric)                           |
| `tk_station_open`                                | Station open metric (1=open, 0=closed)                            |
| `tk_station_price_euro`                          | Station product prices in EUR                                     |
