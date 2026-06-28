package httpclient

import (
	"crypto/tls"
	"time"

	"resty.dev/v3"
)

type Client struct {
	resty *resty.Client
}

func New(timeout time.Duration, insecure bool) *Client {
	r := resty.New()
	r.SetTimeout(timeout)

	if insecure {
		r.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	}

	return &Client{resty: r}
}

func (c *Client) Get(url string, headers map[string]string) (int, time.Duration, error) {
	req := c.resty.R()

	for k, v := range headers {
		req.SetHeader(k, v)
	}

	start := time.Now()
	resp, err := req.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		return 0, elapsed, err
	}

	return resp.StatusCode(), elapsed, nil
}

func (c *Client) Close() error {
	return c.resty.Close()
}
