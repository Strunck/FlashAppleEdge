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

func HandleIndexTbl(ds State) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		sse := datastar.NewSSE(w, r)

		err := sse.PatchElements(loadIndexTbl(ds))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

	})
}

func loadIndexTbl(ds State) string {
	html := ""
	for l, line := range ds.Cfg.Lines {
		for i := 0; i < line.IdCount; i++ {
			f1 := ds.Units[l][i].Reg.Mess.F1
			f2 := ds.Units[l][i].Reg.Mess.F2
			y1 := float64(ds.Units[l][i].Reg.Mess.Y1) / 10
			y2 := float64(ds.Units[l][i].Reg.Mess.Y2) / 10
			ts := ds.Units[l][i].Reg.Mess.TimeStamp.Format("01-02 15:04:05")

			html += fmt.Sprintf(`
				<tr id="messwerte" data-on:click="window.location.href = 'unit.html?line=%d&uid=%d'">
					<td id="raum">%s</td>
					<td id="f1">%d</td>
					<td id="f2">%d</td>
					<td id="y1">%.1f &percnt;</td>
					<td id="y2">%.1f &percnt;</td>
					<td id="ts">%s</td>
					<td id="com">%s#%02d</td>
				</tr>
			`, l, i, line.Ort, f1, f2, y1, y2, ts, line.Url, line.Id[i]) + "\n"
		}
	}
	html = fmt.Sprintf(`<tbody id="indextable">%s</tbody>`, html)
	//fmt.Println("HandleIndexTbl", html)
	return html
}

func HandleUnitCSV(ds State) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sse := datastar.NewSSE(w, r)

		linestr := r.URL.Query().Get("line")
		l, errMsg, ok := validateParamLine(linestr, ds.Cfg)
		if !ok {
			http.Error(w, errMsg, http.StatusBadRequest)
			return
		}
		unitstr := r.URL.Query().Get("unit")
		u, errMsg, ok := validateParamUnit(unitstr, ds.Cfg, l)
		if !ok {
			http.Error(w, errMsg, http.StatusBadRequest)
			return
		}

		err := sse.PatchElementTempl(listCSVdata(ds.Units[l][u]))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})
}
