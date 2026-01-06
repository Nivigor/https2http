// rproxy
package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"gopkg.in/ini.v1"
)

type Handle struct {
	urlR     *url.URL
	anyQuery bool
	query    map[string]bool
}

func (h *Handle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rewrite := func(r *httputil.ProxyRequest) {
		r.SetURL(h.urlR)
		r.Out.Host = r.In.Host
		r.SetXForwarded()
	}
	if h.anyQuery || h.query[r.URL.RawQuery] {
		proxy := &httputil.ReverseProxy{Rewrite: rewrite}
		proxy.ServeHTTP(w, r)
	} else {
		log.Print(r.Method, "-", r.RemoteAddr, r.URL)
		fmt.Fprintln(w, "Pook!")
	}
}

func main() {
	cfg, err := ini.Load("https2http.ini")
	if err != nil {
		fmt.Printf("Fail to read ini file: %v\n", err)
		os.Exit(1)
	}
	urlStr := cfg.Section("").Key("Back_URL").MustString("http://localhost:80/")
	Front_port := cfg.Section("").Key("Front_port").MustInt(443)
	Cert_file := cfg.Section("").Key("Cert_file").MustString("fullchain.pem")
	Key_file := cfg.Section("").Key("Key_file").MustString("privkey.pem")

	anyQuery := !cfg.Section("").HasKey("Query")
	var query = map[string]bool{}
	if !anyQuery {
		Query := cfg.Section("").Key("Query").Strings(",")
		for _, s := range Query {
			query[s] = true
		}
	}
	urlR, _ := url.Parse(urlStr)
	h := &Handle{urlR, anyQuery, query}
	if err := http.ListenAndServeTLS(fmt.Sprintf(":%d", Front_port),
		Cert_file, Key_file, h); err != nil {
		log.Panic(err)
	}
}
