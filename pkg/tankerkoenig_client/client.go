package tankerkoenig_client

import (
	"github.com/webdevops/go-common/log/slogger"
	resty "resty.dev/v3"
)

const (
	TankerkoenigAPIEndpoint = "https://creativecommons.tankerkoenig.de"
)

type Client struct {
	logger *slogger.Logger
	resty  *resty.Client
	apiKey string
}

func NewClient(logger *slogger.Logger, apikey string) *Client {
	ret := &Client{
		logger: logger,
		apiKey: apikey,
	}
	ret.Init()
	return ret
}

func (c *Client) Init() {
	c.resty = resty.New()
	c.resty.SetBaseURL(TankerkoenigAPIEndpoint)
}

func (c *Client) SetUserAgent(userAgent string) {
	c.resty.SetHeader("User-Agent", userAgent)
}
