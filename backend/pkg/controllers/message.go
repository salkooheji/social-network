package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"socialNetwork/pkg/utils"
	"socialNetwork/pkg/websocket"
)

// -----------------------------------------------------------------------------
// SendMessage
// Persists the message, creates notifications, and broadcasts via WebSocket.
// -----------------------------------------------------------------------------
func SendMessage(w http.ResponseWriter, r *http.Request) {
	senderID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var message models.Message
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	message.SenderID = senderID
	message.CreatedAt = time.Now()

	// 1) Persist
	id, err := services.SaveMessage(&message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	message.ID = id

	// 2) Notifications
	if message.ReceiverID != nil {
		notif := models.Notification{
			UserID:     *message.ReceiverID,
			FromUserID: &senderID,
			Type:       "message_private",
			Content:    message.Content,
		}
		if err := services.CreateNotification(notif); err != nil {
			log.Printf("❌ Failed to notify private message: %v", err)
		}
	} else if message.GroupID != nil {
		memberIDs, err := services.GetGroupMemberIDs(*message.GroupID)
		if err != nil {
			log.Printf("❌ Failed to load group members for notif: %v", err)
		} else {
			for _, uid := range memberIDs {
				if uid == senderID {
					continue
				}
				notif := models.Notification{
					UserID:     uid,
					FromUserID: &senderID,
					GroupID:    message.GroupID,
					Type:       "message_group",
					Content:    message.Content,
				}
				if err := services.CreateNotification(notif); err != nil {
					log.Printf("❌ Failed to notify group message to %d: %v", uid, err)
				}
			}
		}
	}

	// 3) WebSocket broadcast
	hub := websocket.GetHub()
	if message.ReceiverID != nil {
		hub.SendPrivateMessage(
			message.SenderID,
			*message.ReceiverID,
			message.Content,
			int64(message.ID),
			message.CreatedAt,
			message.TempID,
		)
	} else if message.GroupID != nil {
		hub.SendGroupMessage(
			message.SenderID,
			*message.GroupID,
			message.Content,
			int64(message.ID),
			message.CreatedAt,
			message.TempID,
		)
	}

	// 4) Response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Message sent successfully",
		"data":    message,
	})
}

// -----------------------------------------------------------------------------
// GetPrivateMessages
// Returns only the 1:1 thread between the current user and targetUserID.
// Signature MUST match routes.go call: (w, r, targetUserID int)
// -----------------------------------------------------------------------------
func GetPrivateMessages(w http.ResponseWriter, r *http.Request, targetUserID int) {
	currentUserID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	msgs, err := services.GetPrivateMessages(currentUserID, targetUserID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch private messages: %v", err), http.StatusInternalServerError)
		return
	}

	// If your services layer returns proper types (time.Time etc.), you can just pass through.
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(msgs)
}

// -----------------------------------------------------------------------------
// GetConversations
// Private DM conversation list for the current user.
// -----------------------------------------------------------------------------
func GetConversations(w http.ResponseWriter, r *http.Request) {
	currentUserID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	const query = `
    SELECT 
        u.id AS user_id,
        u.first_name || ' ' || u.last_name AS name,
        u.avatar,
        last_msg.content AS last_message,
        last_msg.created_at AS last_message_time
    FROM (
        SELECT 
            CASE 
                WHEN sender_id = ? THEN receiver_id
                WHEN receiver_id = ? THEN sender_id
            END AS partner_id,
            MAX(id) AS last_message_id
        FROM messages
        WHERE (sender_id = ? OR receiver_id = ?)
          AND group_id IS NULL
        GROUP BY partner_id
    ) AS conv
    JOIN users u ON u.id = conv.partner_id
    JOIN messages last_msg ON last_msg.id = conv.last_message_id
    ORDER BY last_msg.created_at DESC`

	rows, err := db.DB.Query(query,
		currentUserID,
		currentUserID,
		currentUserID,
		currentUserID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Conversation struct {
		UserID      int       `json:"userId"`
		Name        string    `json:"name"`
		Avatar      string    `json:"avatar"`
		LastMessage string    `json:"lastMessage"`
		LastTime    time.Time `json:"lastTime"`
		Unread      int       `json:"unread"`
	}

	var conversations []Conversation
	for rows.Next() {
		var conv Conversation
		var lastTimeRaw string

		if err := rows.Scan(
			&conv.UserID,
			&conv.Name,
			&conv.Avatar,
			&conv.LastMessage,
			&lastTimeRaw,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Try common formats
		if t, err := time.Parse("2006-01-02 15:04:05", lastTimeRaw); err == nil {
			conv.LastTime = t
		} else if t2, err2 := time.Parse(time.RFC3339, lastTimeRaw); err2 == nil {
			conv.LastTime = t2
		} else {
			log.Printf("❌ GetConversations: could not parse time %q", lastTimeRaw)
			conv.LastTime = time.Now()
		}

		conv.Unread = 0
		conversations = append(conversations, conv)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(conversations)
}
