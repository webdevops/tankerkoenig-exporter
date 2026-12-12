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
      --tankerkoenig.location=                     Tankerkoenig location (lat,long, lat,long@radius, geohash or geohash@radius) (env var
                                                   delimiter is space) [$TANKERKOENIG_LOCATION]
      --tankerkoenig.radius=                       Tankerkoenig default radius (if not set on location) (default: 10) [$TANKERKOENIG_RADIUS]
      --tankerkoenig.wait=                         Tankerkoenig wait time after every fetch (default: 15s) [$TANKERKOENIG_WAIT]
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

Request [API Key from Tankerkoenig](https://onboarding.tankerkoenig.de/), set at last one location and the exporter will do the rest.

Locations can be specified in following formats:

| Format                        | Example                                 |
|-------------------------------|-----------------------------------------|
| `latitude,longitude`          | `50.111,8.684`  (using default radius)  |
| `latitude,longitude@radius`   | `50.111,8.684@15`                       |
| `geohash`                     | `u0yjjd`        (using default radius)  |
| `geohash@radius`              | `u0yjjd@15`                             |

The exporter uses reasonable scrape and wait times to hopefully avoid Tankerkoenig's rate limits.

> [!CAUTION]
> Tankerkoenig has a very strict rate limit, Tankerkoenig will punish you by blocking your IP address in their firewall
> which results in "connection timeouts".

This exporter tries to use as less api requests as possible and offers caching for restarts.

## Metrics

| Metric                                           | Description                                                       |
|--------------------------------------------------|-------------------------------------------------------------------|
| `tk_station_details`                             | Station details as labels (info metric)                           |
| `tk_station_open`                                | Station open metric (1=open, 0=closed)                            |
| `tk_station_price_euro`                          | Station product prices in EUR                                     |
