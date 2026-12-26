package stat

import (
	"go/adv-demo/configs"
	"go/adv-demo/pkg/middleware"
	"go/adv-demo/pkg/response"
	"net/http"
	"time"
)

const (
	GroupByDay   = "day"
	GroupByMonth = "month"
)

type StatHandlerDependencies struct {
	*configs.Config
	StatRepository *StatRepository
}

type StatHandler struct {
	*configs.Config
	StatRepository *StatRepository
}

func NewStatHandler(router *http.ServeMux, dependencies StatHandlerDependencies) {
	handler := &StatHandler{
		Config:         dependencies.Config,
		StatRepository: dependencies.StatRepository,
	}

	router.Handle("GET /stat", middleware.IsAuthorized(handler.GetStat(), dependencies.Config))
}

func (h *StatHandler) GetStat() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		from, err := time.Parse(time.DateOnly, r.URL.Query().Get("from"))
		if err != nil {
			http.Error(w, "Invalid from param", http.StatusBadRequest)
			return
		}

		to, err := time.Parse(time.DateOnly, r.URL.Query().Get("to"))
		if err != nil {
			http.Error(w, "Invalid to param", http.StatusBadRequest)
			return
		}

		by := r.URL.Query().Get("by")
		if by != GroupByDay && by != GroupByMonth {
			http.Error(w, "Invalid by param", http.StatusBadRequest)
			return
		}

		stats := h.StatRepository.GetStats(by, from, to)
		response.Json(w, stats, 200)
	}
}
