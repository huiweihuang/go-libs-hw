package httpoperate

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type RestyRequest struct {
	Method             string
	Client             *http.Client
	Ctx                context.Context
	Url                string
	Header             map[string]string
	QueryParam         map[string]string //get使用
	QueryParams        map[string][]string
	Body               interface{} //post使用
	Retry              int
	DoNotParseResponse bool
}

// Execute 执行http请求
func Execute(req *RestyRequest) (*resty.Response, error) {
	if err := checkRequest(req); err != nil {
		return nil, err
	}

	restyClient := resty.NewWithClient(req.Client)
	if req.Retry > 0 {
		restyClient.SetRetryCount(req.Retry)
	}
	newClient := restyClient.R().SetContext(req.Ctx).SetBody(req.Body)
	for k, v := range req.Header {
		newClient.SetHeader(k, v)
	}
	newClient.SetDoNotParseResponse(req.DoNotParseResponse)
	var res *resty.Response
	var err error
	if req.Method == http.MethodPost {
		res, err = newClient.Post(req.Url)
	}
	if req.Method == http.MethodGet {
		newClient = newClient.SetQueryParams(req.QueryParam).SetQueryParamsFromValues(req.QueryParams)
		res, err = newClient.Get(req.Url)
	}
	return res, err
}

func checkRequest(req *RestyRequest) error {
	if req.Ctx == nil || req.Method == "" || req.Client == nil {
		return errors.New("请求参数不完整")
	}
	return nil
}
