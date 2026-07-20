package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleConnections(w http.ResponseWriter, r *http.Request) {
	hub := GetHub()

	// Authenticate using server-side sessions
	userID, err := services.GetUserIDFromRequest(r)
	if err != nil {
		log.Printf("Token/session validation failed for ws: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Upgrade to websocket
	upgrader.CheckOrigin = func(r *http.Request) bool { return true }
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Websocket upgrade error: %v", err)
		return
	}

	client := &Client{
		UserID: userID,
		Conn:   ws,
		send:   make(chan []byte, 256),
	}

	// Register the client with the hub
	hub.register <- client
	log.Printf("Client registered: %d", userID)

	// Read loop - handle incoming messages synchronously here
	for {
		var msg map[string]interface{}
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			hub.unregister <- client
			break
		}

		if msg == nil {
			continue
		}

		log.Printf("Received WebSocket message: %+v", msg)

		// Handle different message types
		if msgType, ok := msg["type"]; ok {
			switch msgType {
			case "private_message":
				handlePrivateMessage(msg, userID, hub)
			case "group_message":
				handleGroupMessage(msg, userID, hub)
			case "event_response":
				handleEventResponse(msg, userID, hub)
			case "ping": // respond with pong to keep connection alive
				pongMsg := map[string]interface{}{
					"type":      "pong",
					"timestamp": time.Now().Unix(),
				}
				pongData, _ := json.Marshal(pongMsg)
				client.send <- pongData
			default:
				log.Printf("Unknown message type: %v", msgType)
			}
		} else if isEvent, ok := msg["isEvent"].(bool); ok && isEvent {
			// optional event handling path if present
			handleEventResponse(msg, userID, hub)
		}
	}
}


func handlePrivateMessage(msg map[string]interface{}, senderID int, hub *Hub) {
	receiverID, _ := msg["receiverId"].(float64)
	content, _ := msg["content"].(string)
	tempID, _ := msg["tempId"].(float64)

	recvID := int(receiverID)
	message := models.Message{
		SenderID:   senderID,
		ReceiverID: &recvID,
		Content:    content,
		CreatedAt:  time.Now(),
		TempID:     int64(tempID),
	}

	id, err := services.SaveMessage(&message)
	if err != nil {
		log.Printf("Error saving private message: %v", err)
		return
	}

	// --- Notification added with sender info ---
	if senderID != recvID {
		sender, err := services.GetUserBasicInfo(senderID)
		if err != nil {
			log.Printf("Error fetching sender info for notification: %v", err)
			sender = &models.User{} // fallback empty
		}

		notif := models.Notification{
			UserID:     recvID,
			FromUserID: &senderID,
			Type:       "message",
			Content:    "sent you a message",
			Sender:     *sender, // 👈 include sender info
		}

		if err := services.CreateNotification(notif); err != nil {
			log.Printf("Failed to create message notification: %v", err)
		} else {
			notifBytes, _ := json.Marshal(map[string]interface{}{
				"type":    "notification",
				"payload": notif,
			})
			hub.SendToUser(recvID, notifBytes)
		}
	}
	hub.SendPrivateMessage(senderID, recvID, content, id, message.CreatedAt, message.TempID)
}

func handleGroupMessage(msg map[string]interface{}, senderID int, hub *Hub) {
	// Parse group ID
	groupIDf, ok := msg["groupId"].(float64)
	if !ok {
		log.Printf("Invalid groupId: %v", msg["groupId"])
		return
	}
	gid := int(groupIDf)

	// Verify membership
	isMember, err := services.IsGroupMember(gid, senderID)
	if err != nil {
		log.Printf("Error checking group membership: %v", err)
		return
	}
	if !isMember {
		log.Printf("User %d is not a member of group %d", senderID, gid)
		return
	}

	// === Event creation branch ===
	if isEvent, _ := msg["isEvent"].(bool); isEvent {
		handleEventCreation(msg, senderID, gid, hub)
		return
	}

	// === Normal group message branch ===
	if content, ok := msg["content"].(string); ok {
		tempIDf, _ := msg["tempId"].(float64)
		message := models.Message{
			SenderID:  senderID,
			GroupID:   &gid,
			Content:   content,
			CreatedAt: time.Now(),
			TempID:    int64(tempIDf),
		}
		
		id, err := services.SaveMessage(&message)
		if err != nil {
			log.Printf("Error saving group message: %v", err)
			return
		}

		// Create notifications for other group members
		memberIDs, err := services.GetGroupMemberIDs(gid)
		if err != nil {
			log.Printf("Error getting group members for notifications: %v", err)
		} else {
			for _, uid := range memberIDs {
				if uid == senderID {
					continue
				}

				senderPtr, err := services.GetUserBasicInfo(senderID)
				if err != nil {
					log.Printf("Error fetching sender info for group notification: %v", err)
					senderPtr = &models.User{} // fallback empty
				}

				notif := models.Notification{
					UserID:     uid,
					FromUserID: &senderID,
					GroupID:    &gid,
					Type:       "group_message",
					Content:    "sent a message in your group",
					Sender:     *senderPtr, // 👈 dereference pointer
				}

				if err := services.CreateNotification(notif); err != nil {
					log.Printf("Notification error for user %d: %v", uid, err)
				} else {
					notifBytes, _ := json.Marshal(map[string]interface{}{
						"type":    "notification",
						"payload": notif,
					})
					hub.SendToUser(uid, notifBytes)
				}
			}
		}

		// Broadcast via WebSocket to all group members
		hub.SendGroupMessage(
			senderID,
			gid,
			content,
			id,
			message.CreatedAt,
			message.TempID,
		)
	}
}

func handleEventCreation(msg map[string]interface{}, senderID, groupID int, hub *Hub) {
	ed, ok := msg["event"].(map[string]interface{})
	if !ok {
		log.Printf("Invalid event data: %v", msg["event"])
		return
	}

	title, _ := ed["title"].(string)
	description, _ := ed["description"].(string)
	ets, _ := ed["eventTime"].(string)
	
	eventTime, err := time.Parse(time.RFC3339, ets)
	if err != nil {
		log.Printf("Invalid eventTime format: %v", err)
		return
	}

	// Create and save the event
	event := models.Event{
		GroupID:     groupID,
		CreatorID:   senderID,
		Title:       title,
		Description: description,
		EventTime:   eventTime,
		CreatedAt:   time.Now(),
	}
	
	id, err := services.CreateEvent(&event)
	if err != nil {
		log.Printf("Error saving event: %v", err)
		return
	}
	event.ID = int(id)

	// Load the full EventWithResponses (includes creator info and empty responses)
	ewr, err := services.GetEventWithResponses(event.ID, senderID)
	if err != nil {
		log.Printf("Error loading event with responses: %v", err)
		return
	}

	// Broadcast event creation to all group members
	hub.BroadcastEventCreated(ewr)
	log.Printf("✅ Event created and broadcasted: %s (ID: %d)", title, event.ID)
}

func handleEventResponse(msg map[string]interface{}, userID int, hub *Hub) {
	eventIDf, ok := msg["eventId"].(float64)
	if !ok {
		log.Printf("Invalid eventId: %v", msg["eventId"])
		return
	}
	
	response, ok := msg["response"].(string)
	if !ok {
		log.Printf("Invalid response: %v", msg["response"])
		return
	}

	eventID := int(eventIDf)

	// Validate response options
	if response != "going" && response != "not_going" {
		log.Printf("Invalid response option: %s", response)
		return
	}

	// Save the response
	if err := services.RespondToEvent(eventID, userID, response); err != nil {
		log.Printf("Error saving event response: %v", err)
		return
	}

	// Get updated event with all responses
	ewr, err := services.GetEventWithResponses(eventID, userID)
	if err != nil {
		log.Printf("Error reloading event responses: %v", err)
		return
	}

	// Broadcast the update to all group members
	hub.BroadcastEventResponse(ewr)
	log.Printf("✅ Event response updated and broadcasted: User %d -> %s for Event %d", 
		userID, response, eventID)
}