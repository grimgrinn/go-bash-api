package api

import (
	"encoding/json"
	"log"
	"net/http"
)

type CallbackRequest struct {
	User   string `json:"user"`
	Script string `json:"script"`
	Action string `json:"action"`
	Time   string `json:"time"`
}

func CallbackHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CallbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	log.Printf("[%s]\nAction: %s\nScript: %s\nTime: %s\n", req.User, req.Action, req.Script, req.Time)

	w.WriteHeader(http.StatusOK)
}
