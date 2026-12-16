package device

import (
	"fmt"
	"net/http"

	"github.com/nats-io/nats.go"
	"github.com/starfederation/datastar-go/datastar"
)

const LatestMessageCount = 30

func HandleLogMsg(ds State) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sse := datastar.NewSSE(w, r)

		msgBufferChannel := make(chan *nats.Msg, LatestMessageCount)

		nsub, err := ds.chanLatestMsg(msgBufferChannel)
		if err != nil {
			http.Error(w, "error subscribing to NATS messages", http.StatusInternalServerError)
			return
		}
		defer nsub.Unsubscribe()

		// Get latest NATS messages, until r.Context() is done
		for {
			select {
			case <-r.Context().Done():
				return
			case msg := <-msgBufferChannel:
				strBuffer := []LatestNatsMessage{
					{
						Subject: msg.Subject,
						Data:    string(msg.Data),
					},
				}

			drainLoop:
				for len(strBuffer) < LatestMessageCount {
					select {
					case additionalMsg := <-msgBufferChannel:
						strBuffer = append(strBuffer, LatestNatsMessage{
							Subject: additionalMsg.Subject,
							Data:    string(additionalMsg.Data),
						})
					default:
						break drainLoop
					}
				}

				if err := sse.PatchElementTempl(LatestNatsMessages(strBuffer)); err != nil {
					http.Error(w, "Error initializing DataStar SSE", http.StatusInternalServerError)
					return
				}
			}
		}
	})
}

func HandleUnitCSV(ds State) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sse := datastar.NewSSE(w, r)

		linestr := r.URL.Query().Get("line")
		l, errMsg, ok := validateParamLine(linestr, ds.Cfg)
		if !ok {
			fmt.Println("Invalid line parameter", errMsg)
			if err := patchUnitTableError(sse, errMsg); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			return
		}
		unitstr := r.URL.Query().Get("unit")
		u, errMsg, ok := validateParamUnit(unitstr, ds.Cfg, l)
		if !ok {
			fmt.Println("Invalid unit parameter", errMsg)
			if err := patchUnitTableError(sse, errMsg); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			return
		}

		err := sse.PatchElementTempl(listCSVdataAsArray(ds.Units[l][u]))
		if err != nil {
			fmt.Println("PatchElementTempl failed")
			fmt.Println(err)
			if patchErr := patchUnitTableError(sse, err.Error()); patchErr != nil {
				fmt.Println("PatchElementTempl failed")
				fmt.Println(err.Error())
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			return
		}
	})
}

func patchUnitTableError(sse *datastar.ServerSentEventGenerator, msg string) error {
	fmt.Println(msg)
	msg = msg + "patchUnitTableError called"
	html := fmt.Sprintf(`<div class="table-wrapper" id="unit_table"><div class="error">%s</div></div>`, msg)
	return sse.PatchElements(html)
}
