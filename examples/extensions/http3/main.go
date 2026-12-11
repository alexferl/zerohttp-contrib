package main

import (
	"log"
	"net/http"

	"go.zerohttp.dev/contrib/extensions/http3/v2"
	zh "go.zerohttp.dev/zerohttp/v2"
	"go.zerohttp.dev/zerohttp/v2/httpx"
)

func main() {
	certFile, keyFile := "localhost+2.pem", "localhost+2-key.pem"

	app := zh.New(
		zh.Config{
			TLS: zh.TLSConfig{
				Addr:     ":8443",
				CertFile: certFile,
				KeyFile:  keyFile,
			},
		},
	)

	app.GET("/", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set(httpx.HeaderContentType, httpx.MIMETextPlain)
		_, err := w.Write([]byte("Hello over HTTP/3!\n"))
		return err
	}))

	// Create HTTP/3 server using the contrib adapter
	h3Server := http3.New(":8443", app)
	app.SetHTTP3Server(h3Server)

	// Start HTTPS server - HTTP/3 starts automatically!
	log.Fatal(app.StartTLS(certFile, keyFile))
}
