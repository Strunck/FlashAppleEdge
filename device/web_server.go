package device

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"

	"github.com/a-h/templ"
)

const port = ":8099"

//go:embed static/*
var content embed.FS

func RunWebServer(ds State, errCh chan error, httpStarted chan bool) {

	mux := http.NewServeMux()

	webFS, err := fs.Sub(content, "static")
	if err != nil {
		errCh <- fmt.Errorf("Error creating sub filesystem: %v\n", err)
		return
	}
	staticFS := http.StripPrefix("/static/", http.FileServer(http.FS(webFS)))
	mux.Handle("/static/", staticFS)

	mux.Handle("/", templ.Handler(BaseHtml(IndexContent())))

	mux.Handle("/metrics", ds.Metrics.MetricsHandler())

	//  -- Datastar endpoints
	mux.Handle("/indextbl", HandleIndexTbl(ds))
	mux.Handle("/messages", HandleLogMsg(ds))

	mux.Handle("/api", HandleAPI(ds))
	mux.Handle("/api/config", HandleGetConfig(ds))
	mux.Handle("/api/trigger", HandleTrigger(ds))
	mux.Handle("/api/unit", HandleUnitCSV(ds))

	listener, err := net.Listen("tcp", port)
	if err != nil {
		errCh <- fmt.Errorf("Error binding HTTP listener: %v\n", err)
		return
	}

	httpStarted <- true

	fmt.Println("Starting HTTP server on port", port)
	err = http.Serve(listener, mux)

	if err != nil {
		errCh <- fmt.Errorf("Error starting server: %v\n", err)
		return
	} else {
		fmt.Println("HTTP server started successfully")
	}
}
