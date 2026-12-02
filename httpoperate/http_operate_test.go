package httpoperate

import (
	"context"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHttpOperate(t *testing.T) {
	postBodyStr := "post Body str"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /":
			if r.Header.Get("Header1") != "xx" {
				t.Errorf("test get / header fail. %s=%s expect %s", "Header1", r.Header.Get("Header1"), "xx")
			}
			if r.URL.Query().Get("x") != "1" {
				t.Errorf("test get / query fail. %s=%s expect %s", "x", r.URL.Query().Get("x"), "1")
			}
			aValues := r.URL.Query()["a"]
			aStr := strings.Join(aValues, ",")
			if aStr != "0,1" {
				t.Errorf("test get / query fail. %s=%s expect %s", "a", aStr, "0,1")
			}
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `ok`)
			return
		case "POST /":
			b, err := ioutil.ReadAll(r.Body)
			if err != nil {
				t.Errorf("test post / fail. read body fail: %v", err)
			}
			bStr := string(b)
			if bStr != postBodyStr {
				t.Errorf("test post / fail. body %s expect %s", bStr, postBodyStr)
			}
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `POST ok`)
			return
		default:
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))
	defer ts.Close()

	{
		res, err := Execute(&RestyRequest{
			Method: "GET",
			Client: http.DefaultClient,
			Ctx: context.Background(),
			Url: ts.URL + "/",
			Header: map[string]string{"header1": "xx"},
			QueryParam: map[string]string{"x": "1"},
			QueryParams: map[string][]string{"a": {"0", "1"}},
		})
		if err != nil {
			t.Errorf("test get / fail. err: %v", err)
		}
		if res.String() != "ok" {
			t.Errorf("test get / fail. response: %s expect %s", res.String(), "ok")
		}
	}
	{
		res, err := Execute(&RestyRequest{
			Method: "POST",
			Client: http.DefaultClient,
			Ctx: context.Background(),
			Url: ts.URL + "/",
			Header: map[string]string{"header1": "xx"},
			QueryParam: map[string]string{"x": "1"},
			QueryParams: map[string][]string{"a": {"0", "1"}},
			Body: postBodyStr,
		})
		if err != nil {
			t.Errorf("test post / fail. err: %v", err)
		}
		if res.String() != "POST ok" {
			t.Errorf("test post / fail. response: %s expect %s", res.String(), "POST ok")
		}
	}
}
