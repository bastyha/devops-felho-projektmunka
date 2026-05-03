package controllers

import (
	"gardener_social_media/errs"
	"net/http"

	"github.com/gofrs/uuid/v5"
)

var hubTable = make(map[uuid.UUID]*Hub)

func RegisterWs() {
	http.HandleFunc("/ws/{id}", wsHandler)
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := extractUuidByName(r, "id")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	hub, ok := hubTable[id]
	if !ok {
		hubTable[id] = newHub()
		hub = hubTable[id]
		go hub.run()
	}
	serveWs(hub, w, r)
}

func BroadcastById(id uuid.UUID, msg string) error{
	hub, ok := hubTable[id]
	if !ok{
		return errs.ForbiddenErr{}
	}
	hub.BroadcastMessage(msg)
	return nil
}
