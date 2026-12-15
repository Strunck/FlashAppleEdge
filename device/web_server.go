package device

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strconv"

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

	mux.Handle("/", templ.Handler(BaseHtml(IndexContent(ds))))
	mux.Handle("/unit", HandleUnitPage(ds))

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

func HandleUnitPage(ds State) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		line, unit := resolveUnitSelection(r, ds.Cfg)
		prevHref, nextHref := unitNavigationLinks(ds.Cfg, line, unit)
		if err := BaseHtml(UnitPage(ds, line, unit, prevHref, nextHref)).Render(r.Context(), w); err != nil {
			http.Error(w, fmt.Sprintf("failed to render unit page: %v", err), http.StatusInternalServerError)
			return
		}
	})
}

func resolveUnitSelection(r *http.Request, cfg Config) (line int, unit int) {
	line = 0
	unit = 0

	lineStr := r.URL.Query().Get("line")
	if lineStr != "" {
		if parsedLine, err := strconv.Atoi(lineStr); err == nil && parsedLine >= 0 && parsedLine < cfg.Count {
			line = parsedLine
		}
	}

	unitStr := r.URL.Query().Get("unit")
	if unitStr != "" {
		if parsedUnit, err := strconv.Atoi(unitStr); err == nil && parsedUnit >= 0 && parsedUnit < cfg.Lines[line].IdCount {
			unit = parsedUnit
			return line, unit
		}
	}

	uidStr := r.URL.Query().Get("uid")
	if uidStr != "" {
		if uid, err := strconv.Atoi(uidStr); err == nil {
			for i, configuredID := range cfg.Lines[line].Id {
				if configuredID == uid {
					unit = i
					return line, unit
				}
			}
		}
	}

	return line, unit
}

func unitNavigationLinks(cfg Config, line int, unit int) (prevHref string, nextHref string) {
	currentFlatIndex := 0
	totalUnits := 0

	for l, configuredLine := range cfg.Lines {
		for i := 0; i < configuredLine.IdCount; i++ {
			if l == line && i == unit {
				currentFlatIndex = totalUnits
			}
			totalUnits++
		}
	}

	if totalUnits <= 1 {
		same := fmt.Sprintf("/unit?line=%d&unit=%d", line, unit)
		return same, same
	}

	prevFlatIndex := (currentFlatIndex - 1 + totalUnits) % totalUnits
	nextFlatIndex := (currentFlatIndex + 1) % totalUnits

	prevLine, prevUnit := flatIndexToUnit(cfg, prevFlatIndex)
	nextLine, nextUnit := flatIndexToUnit(cfg, nextFlatIndex)

	prevHref = fmt.Sprintf("/unit?line=%d&unit=%d", prevLine, prevUnit)
	nextHref = fmt.Sprintf("/unit?line=%d&unit=%d", nextLine, nextUnit)
	return prevHref, nextHref
}

func flatIndexToUnit(cfg Config, target int) (line int, unit int) {
	flatIndex := 0
	for l, configuredLine := range cfg.Lines {
		for i := 0; i < configuredLine.IdCount; i++ {
			if flatIndex == target {
				return l, i
			}
			flatIndex++
		}
	}
	return 0, 0
}
