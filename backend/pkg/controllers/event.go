package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"socialNetwork/pkg/utils"
	"socialNetwork/pkg/websocket"
)

// POST /api/groups/{groupId}/events
func CreateEvent(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var event models.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	event.CreatorID = userID
	event.GroupID = groupID
	event.CreatedAt = time.Now()

	if event.EventTime.Before(time.Now()) {
		http.Error(w, "Event time must be in the future", http.StatusBadRequest)
		return
	}

	id, err := services.CreateEvent(&event)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	event.ID = int(id)

	json.NewEncoder(w).Encode(event)
}

// POST /api/groups/{groupId}/events/respond
func RespondToEvent(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var body struct {
		EventID  int    `json:"eventId"`
		Response string `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 1) Persist
	if err := services.RespondToEvent(body.EventID, userID, body.Response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 2) Reload full responses (with names)
	ewrr, err := services.GetEventWithResponses(body.EventID, userID)
	if err != nil {
		log.Printf("Error reloading event responses: %v", err)
	}
	ewrr.UserStatus = ""

	// 3) Broadcast update
	hub := websocket.GetHub()
	hub.BroadcastEventResponse(ewrr)

	w.WriteHeader(http.StatusOK)
}

func GetGroupEvents(w http.ResponseWriter, r *http.Request, groupID int) {
	_, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	events, err := services.GetGroupEvents(groupID)
	if err != nil {
		http.Error(w, "Failed to get group events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

func GetEvent(w http.ResponseWriter, r *http.Request, eventID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	event, err := services.GetEventWithResponses(eventID, userID)
	if err != nil {
		http.Error(w, "Failed to get event", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(event)
}