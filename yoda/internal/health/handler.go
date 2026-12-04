package health

import (
	"elguja/internal/httputil"
	"net/http"
)

type Handler struct {
	EngineHost string
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	engineStatus := "ok"

	resp, err := http.Get(h.EngineHost + "/health")
	if err != nil {
		engineStatus = "error"
	} else {
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			engineStatus = "error"
		}
	}

	status := "ok"
	code := http.StatusOK
	if engineStatus == "error" {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	httputil.WriteJSON(w, map[string]string{
		"status":        status,
		"elguja_engine": engineStatus,
	}, code)
}
