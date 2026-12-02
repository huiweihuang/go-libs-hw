package httpoperate

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-resty/resty/v2"
)

// MakeServiceClient 创建服务调用client实例，通过该实例的所有请求共享同一http client
func MakeServiceClient(client *http.Client, opts ...Option) IServiceClient {
	cfg := config{headers: make(map[string]string)}
	for _, option := range opts {
		option(&cfg)
	}
	return &serviceClient{client: client, config: cfg}
}

type IServiceClient interface {
	Request(ctx context.Context, req *RestyRequest) (*resty.Response, error)
}

var _ IServiceClient = &serviceClient{}

type serviceClient struct {
	client *http.Client
	config
}

func (c *serviceClient) Request(ctx context.Context, req *RestyRequest) (*resty.Response, error) {
	if ctx != nil && req.Ctx == nil {
		req.Ctx = ctx
	}
	if req.Client == nil {
		req.Client = c.client
	}

	if len(c.headers) > 0 {
		if req.Header == nil {
			req.Header = make(map[string]string)
		}
		for k, v := range c.headers {
			req.Header[k] = v
		}
	}
	if c.useJson {
		if req.Header == nil {
			req.Header = make(map[string]string)
		}
		req.Header["Content-Type"] = "application/json;charset=utf-8"
	}
	res, err := Execute(req)
	if err != nil {
		return res, fmt.Errorf("http METHOD(%s) URL(%s) error(%w)", req.Method, req.Url, err)
	}
	if c.statusCheck != nil {
		statusErr := c.statusCheck(res.StatusCode())
		if statusErr != nil {
			return res, fmt.Errorf("http METHOD(%s) URL(%s) error(%w)", req.Method, req.Url, statusErr)
		}
	}
	return res, err
}