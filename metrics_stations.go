package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/mmcloughlin/geohash"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/webdevops/go-common/prometheus/collector"
)

type (
	MetricsCollectorStations struct {
		collector.Processor

		Locations []MetricsCollectorStationLocations

		prometheus struct {
			stationDetail *prometheus.GaugeVec
			stationPrice  *prometheus.GaugeVec
			stationOpen   *prometheus.GaugeVec
		}
	}

	MetricsCollectorStationLocations struct {
		Latitude, Longitude string
		Radius              float64
	}
)

func (m *MetricsCollectorStations) Setup(collector *collector.Collector) {
	m.Processor.Setup(collector)

	m.prometheus.stationDetail = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tk_station_details",
			Help: "Station details info metric",
		},
		[]string{"id", "name", "zip", "address", "city", "latitude", "longitude", "geohash", "brand"},
	)
	m.Collector.RegisterMetricList("stationDetail", m.prometheus.stationDetail, true)

	m.prometheus.stationPrice = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tk_station_price_euro",
			Help: "Station price information",
		},
		[]string{"id", "product"},
	)
	m.Collector.RegisterMetricList("stationPrice", m.prometheus.stationPrice, true)

	m.prometheus.stationOpen = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "tk_station_open",
			Help: "Open status of station (1=open, 0=closed)",
		},
		[]string{"id"},
	)
	m.Collector.RegisterMetricList("stationOpen", m.prometheus.stationOpen, true)
}

func (m *MetricsCollectorStations) Reset() {
}

func (m *MetricsCollectorStations) Collect(callback chan<- func()) {
	stationDetailMetricList := m.Collector.GetMetricList("stationDetail")
	stationPriceMetricList := m.Collector.GetMetricList("stationPrice")
	stationOpenMetricList := m.Collector.GetMetricList("stationOpen")

	waitDuration := Opts.Tankerkoenig.WaitTime

	for i, location := range m.Locations {
		lastLocationInSlice := i < len(m.Locations)-1
		response, err := TankerkoenigClient.List(location.Latitude, location.Longitude, location.Radius)
		if err != nil {
			panic(err)
		}

		for _, station := range response.Stations {
			stationDetailMetricList.AddInfo(prometheus.Labels{
				"id":        station.Id,
				"name":      station.Name,
				"address":   fmt.Sprintf("%s %s", station.Street, station.HouseNumber),
				"city":      station.Place,
				"zip":       fmt.Sprintf("%d", station.PostCode),
				"latitude":  fmt.Sprintf("%f", station.Lat),
				"longitude": fmt.Sprintf("%f", station.Lng),
				"geohash":   geohash.Encode(station.Lat, station.Lng),
				"brand":     station.Brand,
			})

			stationPriceMetricList.AddIfNotNilAndGreaterZero(prometheus.Labels{"id": station.Id, "product": "diesel"}, station.Diesel)
			stationPriceMetricList.AddIfNotNilAndGreaterZero(prometheus.Labels{"id": station.Id, "product": "e5"}, station.E5)
			stationPriceMetricList.AddIfNotNilAndGreaterZero(prometheus.Labels{"id": station.Id, "product": "e10"}, station.E10)

			stationOpenMetricList.AddBool(prometheus.Labels{"id": station.Id}, station.IsOpen)
		}

		// wait (except last item)
		if lastLocationInSlice && waitDuration.Seconds() > 0 {
			m.Logger().Debug("waiting for next location", slog.String("duration", waitDuration.String()))
			time.Sleep(waitDuration)
		}
	}
}
