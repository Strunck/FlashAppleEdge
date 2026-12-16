package device

import (
	"fmt"
	"net/http"
	"strconv"
)

func HandleTrigger(ds State) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// get the query parameters
		query := r.URL.Query()
		// You can access query parameters like this:
		line := query.Get("line")
		unit := query.Get("unit")
		trig := query.Get("trig")

		//DEBUG
		msg := fmt.Sprintf("Received trigger request: line=%s, unit=%s, trig=%s\n", line, unit, trig)
		ds.publishMsg(msg, true)

		ok, l, u, tt, errMsg := validateParams(ds.Cfg, line, unit, trig)

		if !ok {
			http.Error(w, errMsg, http.StatusBadRequest)
			return
		}
		if err := ds.Units[l][u].Reg.Trig.Write(ds.Units[l][u].m, tt); err != nil {
			ds.publishMsg(fmt.Sprintf("failed to trigger %s! Error: %v", trig, err), true)
			http.Error(w, fmt.Sprintf("failed to write trigger: %v", err), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Trigger received"))

	})
}

// Validiere die übergebenen Parameter für die Web-API-Trigger-Anfrage
func validateParams(cfg Config, line, unit, trig string) (ok bool, l int, u int, trigger TriggerType, errMsg string) {

	ok = true
	errMsg = ""

	l, errMsg, ok = validateParamLine(line, cfg)

	u, errMsg, ok = validateParamUnit(unit, cfg, l)

	if trig == "" {
		errMsg += "trig parameter is required"
	} else {
		switch trig {
		case "Autogain":
			trigger = Autogain
			ok = true

		case "F_Messung":
			trigger = F_Messung
			ok = true

		case "Y_Messung":
			trigger = Y_Messung
			ok = true

		case "Reset":
			trigger = Reset
			ok = true

		default:
			errMsg += "invalid trig parameter - "
			ok = false
		}
	}

	if errMsg == "" {
		return ok, l, u, trigger, ""
	} else {
		return ok, l, u, trigger, errMsg
	}
}

func validateParamLine(linestr string, cfg Config) (line int, errMsg string, ok bool) {
	ok = true
	if linestr == "" {
		errMsg += "line parameter is required - "
		ok = false
	} else {
		var err error
		line, err = strconv.Atoi(linestr)
		if err == nil {
			if line < 0 || line >= cfg.Count {
				errMsg += fmt.Sprintf("line parameter is out of range, must be between 0 and %d - ", cfg.Count-1)
				ok = false
			}
		} else {
			errMsg += "line parameter must be a number - "
			ok = false
		}
	}
	return line, errMsg, ok
}

func validateParamUnit(unitstr string, cfg Config, lc int) (unit int, errMsg string, ok bool) {
	ok = true
	if unitstr == "" {
		errMsg += "unit parameter is required"
		ok = false
	} else {
		var err error
		unit, err = strconv.Atoi(unitstr)
		if err == nil {
			if unit < 0 || unit >= cfg.Lines[lc].IdCount {
				errMsg += fmt.Sprintf("unit parameter is out of range, must be between 0 and %d - ", cfg.Lines[lc].IdCount-1)
				ok = false
			}
		} else {
			errMsg += "unit parameter must be a number - "
			ok = false
		}
	}
	return unit, errMsg, ok
}
