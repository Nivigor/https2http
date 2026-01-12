// https2http
package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"gopkg.in/ini.v1"
)

func main() {
	cfg, err := ini.Load("https2http.ini")
	if err != nil {
		log.Fatalf("Fail to read ini file: %v\n", err)
	}
	s := cfg.Section("")
	urlR, err := url.Parse(s.Key("Back_URL").MustString("http://localhost:80/"))
	if err != nil {
		log.Fatalf("Invalid Back_URL in ini file: %v\n", err)
	}

	oldVersion := s.Key("Front_protocol").
		In("https", []string{"http", "https"}) == "http"
	frontPort := 443
	if oldVersion {
		frontPort = 80
	}
	addr := fmt.Sprintf(":%d", s.Key("Front_port").MustInt(frontPort))
	certFile := s.Key("Cert_file").MustString("fullchain.pem")
	keyFile := s.Key("Key_file").MustString("privkey.pem")

	anyQuery := s.Key("Query").String() == ""
	var query = map[string]bool{}
	if !anyQuery {
		qr := s.Key("Query").Strings(",")
		for _, q := range qr {
			query[q] = true
		}
	}

	proxy := func(w http.ResponseWriter, r *http.Request) {
		rewrite := func(r *httputil.ProxyRequest) {
			r.SetURL(urlR)
			r.Out.Host = r.In.Host
			r.SetXForwarded()
		}
		if anyQuery || query[r.URL.RawQuery] {
			proxy := &httputil.ReverseProxy{Rewrite: rewrite}
			proxy.ServeHTTP(w, r)
		} else {
			log.Print(r.Method, "-", r.RemoteAddr, r.URL)
			http.Error(w, "Error 403. Forbidden", http.StatusForbidden)
		}
	}

	if oldVersion {
		http.ListenAndServe(addr, http.HandlerFunc(proxy))
	} else {
		http.ListenAndServeTLS(addr, certFile, keyFile, http.HandlerFunc(proxy))
	}
}
