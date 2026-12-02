# http operate

## ServiceClient 创建共享client调用客户端【推荐】
```
import "github.com/huiweihuang/go-libs-hw/httpoperate"

sc := httpoperate.MakeServiceClient(http.DefaultClient)
res, err := sc.Request(context.Background(), &httpoperate.RestyRequest{
    Method: "GET",
    Url: ts.URL + "/",
    Header: map[string]string{"header1": "xx"},
    QueryParam: map[string]string{"x": "1"},
    QueryParams: map[string][]string{"a": {"0", "1"}},
})
```

## Execute(req *RestyRequest) (*resty.Response, error)
执行请求，获取响应

## 建议：
- request的client按host共享，避免每次都创建新实例
`如下测试用例，每次新建比共享多近10倍耗时`
    - 不共享  11677959800ns / 10000
    ```
    func TestHttpBenchMark(t *testing.T) {
        ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            switch r.Method + " " + r.URL.Path {
            case "GET /":
                w.WriteHeader(http.StatusOK)
                fmt.Fprintln(w, `ok`)
                return
            default:
                w.WriteHeader(http.StatusInternalServerError)
                return
            }
        }))
        defer ts.Close()

        start := time.Now().UnixNano()
        n := 10000;
        for i := 0; i < n; i++ {
            res, err := Execute(&RestyRequest{
                Method: "GET",
                Client: &http.Client{},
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
        end := time.Now().UnixNano()
        // time.ParseDuration(fmt.Sprintf("%dns", end -start))
        t.Errorf("%dns / %d", end - start, n)
    }
    ```
    - 共享  865280500ns / 10000
    ```
    func TestHttpBenchMarkShare(t *testing.T) {
        ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            switch r.Method + " " + r.URL.Path {
            case "GET /":
                w.WriteHeader(http.StatusOK)
                fmt.Fprintln(w, `ok`)
                return
            default:
                w.WriteHeader(http.StatusInternalServerError)
                return
            }
        }))
        defer ts.Close()

        start := time.Now().UnixNano()
        n := 10000;
        shareClient := http.Client{}
        for i := 0; i < n; i++ {
            res, err := Execute(&RestyRequest{
                Method: "GET",
                Client: &shareClient,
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
        end := time.Now().UnixNano()
        // time.ParseDuration(fmt.Sprintf("%dns", end -start))
        t.Errorf("%dns / %d", end - start, n)
    }
    ```
