package tankerkoenig_client

import (
	"fmt"
	"log/slog"
	"strconv"
)

type (
	ListResponse struct {
		*CommonResponse `json:",inline"`
		Data            string                `json:"data"`
		Stations        []ListResponseStation `json:"stations"`
	}

	ListResponseStation struct {
		Id          string   `json:"id"`
		Name        string   `json:"name"`
		Brand       string   `json:"brand"`
		Street      string   `json:"street"`
		Place       string   `json:"place"`
		Lat         float64  `json:"lat"`
		Lng         float64  `json:"lng"`
		Dist        float64  `json:"dist"`
		Diesel      *float64 `json:"diesel"`
		E5          *float64 `json:"e5"`
		E10         *float64 `json:"e10"`
		IsOpen      bool     `json:"isOpen"`
		HouseNumber string   `json:"houseNumber"`
		PostCode    int      `json:"postCode"`
	}
)

func (c *Client) List(lat, lng string, rad float64) (*ListResponse, error) {
	var response *ListResponse

	c.logger.Info("fetching Tankerkoenig station list", slog.String("lat", lat), slog.String("lng", lng), slog.Float64("rad", rad))

	r, err := c.resty.R().
		SetQueryParams(map[string]string{
			"apikey": c.apiKey,
			"lat":    lat,
			"lng":    lng,
			"rad":    strconv.FormatFloat(rad, 'f', -1, 64),
			"type":   "all",
		}).
		SetResponseExpectContentType("application/json").
		SetResult(&response).
		Get("json/list.php")
	if err != nil {
		return nil, err
	}
	if r.IsStatusFailure() {
		return nil, fmt.Errorf(`got non-success response with status code "%s"`, r.Status())
	}
	if err := response.Error(); err != nil {
		return nil, err
	}

	return response, nil
}
