package httpoperate

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServiceClient(t *testing.T) {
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
		default:
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))
	defer ts.Close()

	{
		sc := MakeServiceClient(http.DefaultClient, WithHeader("header1", "xx"))
		res, err := sc.Request(context.Background(), &RestyRequest{
			Method: "GET",
			Url: ts.URL + "/",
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
}