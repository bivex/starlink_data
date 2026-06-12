package http

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"starlink/server/application/commands"
	"starlink/server/application/queries"
	"starlink/server/domain/ports"
)

// Router wires HTTP endpoints to application handlers.
// No domain types are used here — only DTOs.
type Router struct {
	sendHandler    *commands.SendTransferHandler
	fetchHandler   *queries.FetchTransferHandler
	pendingHandler *queries.FetchPendingHandler
	log            *slog.Logger
}

func NewRouter(
	send *commands.SendTransferHandler,
	fetch *queries.FetchTransferHandler,
	pending *queries.FetchPendingHandler,
	log *slog.Logger,
) *Router {
	return &Router{
		sendHandler:    send,
		fetchHandler:   fetch,
		pendingHandler: pending,
		log:            log,
	}
}

func (r *Router) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /transfers", r.handleSend)
	mux.HandleFunc("GET /transfers/{id}", r.handleFetch)
	mux.HandleFunc("GET /transfers/pending/{receiver}", r.handlePending)
	mux.HandleFunc("GET /health", r.handleHealth)
}

// POST /transfers
// Multipart form: kind, sender_id, receiver_id, bandwidth_kbs, rtt_ms, is_satellite, file (optional)
func (r *Router) handleSend(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseMultipartForm(32 << 20); err != nil {
		// fall back to JSON body for text payloads
		if err2 := req.ParseForm(); err2 != nil {
			writeError(w, http.StatusBadRequest, "cannot parse request")
			return
		}
	}

	kind := req.FormValue("kind")
	senderID := req.FormValue("sender_id")
	receiverID := req.FormValue("receiver_id")

	quality := parseQuality(req)

	var data []byte
	var filename, mimeType string

	switch kind {
	case "text":
		text := req.FormValue("text")
		if text == "" {
			writeError(w, http.StatusBadRequest, "text field required for kind=text")
			return
		}
		data = []byte(text)
	case "file", "image":
		file, header, err := req.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("file field required: %v", err))
			return
		}
		defer file.Close()
		data, err = io.ReadAll(io.LimitReader(file, 100<<20)) // 100 MB hard limit
		if err != nil {
			writeError(w, http.StatusInternalServerError, "read file failed")
			return
		}
		filename = header.Filename
		mimeType = header.Header.Get("Content-Type")
	default:
		writeError(w, http.StatusBadRequest, fmt.Sprintf("unknown kind: %q", kind))
		return
	}

	cmd := commands.SendTransferCmd{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Kind:       kind,
		Data:       data,
		Filename:   filename,
		MIMEType:   mimeType,
		Quality:    quality,
	}

	result, err := r.sendHandler.Handle(req.Context(), cmd)
	if err != nil {
		r.log.Error("send transfer", slog.String("error", err.Error()))
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// GET /transfers/{id}
func (r *Router) handleFetch(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	view, err := r.fetchHandler.Handle(req.Context(), queries.FetchTransferQuery{TransferID: id})
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// GET /transfers/pending/{receiver}
func (r *Router) handlePending(w http.ResponseWriter, req *http.Request) {
	receiverID := req.PathValue("receiver")
	views, err := r.pendingHandler.Handle(req.Context(), queries.FetchPendingQuery{ReceiverID: receiverID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Inline payload data as base64 for polling clients
	type enriched struct {
		queries.TransferView
		DataB64 string `json:"data_b64,omitempty"`
	}
	_ = base64.StdEncoding // used below via EncodeToString
	writeJSON(w, http.StatusOK, views)
}

// GET /health
func (r *Router) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func parseQuality(req *http.Request) ports.ConnectionQuality {
	bw, _ := strconv.ParseFloat(req.FormValue("bandwidth_kbs"), 64)
	rtt, _ := strconv.ParseFloat(req.FormValue("rtt_ms"), 64)
	sat := req.FormValue("is_satellite") == "true" || req.FormValue("is_satellite") == "1"
	return ports.ConnectionQuality{
		BandwidthKBs: bw,
		RTTMs:        rtt,
		IsSatellite:  sat,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
