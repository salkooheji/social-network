package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"socialNetwork/pkg/utils"
	"socialNetwork/pkg/websocket"
)

// GetNotifications retrieves all notifications for a user.
func GetNotifications(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (JWT, session, etc.)
	userID , err := utils.GetUserIDFromContext(r)
if err != nil {
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
	return
}

	// Fetch notifications from the service layer
	notifications, err := services.GetNotificationsByUser(userID)
	if err != nil {
		http.Error(w, "Failed to get notifications", http.StatusInternalServerError)
		return
	}

	// Respond with the list of notifications
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notifications)
}

// MarkNotificationAsRead updates the notification status to "read".
func MarkNotificationAsRead(w http.ResponseWriter, r *http.Request, notificationID int) {
	if err := services.MarkNotificationAsRead(notificationID); err != nil {
		http.Error(w, "Failed to mark notification as read", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Notification marked as read"})
}


// HandleFollowRequest processes follow requests (accept/reject).
func HandleFollowRequest(w http.ResponseWriter, r *http.Request) {
	errorOrigin := "start"

	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in HandleFollowRequest [%s]: %v", errorOrigin, r)
			http.Error(w, fmt.Sprintf("Internal server error (%s): %v", errorOrigin, r), http.StatusInternalServerError)
		}
	}()

	errorOrigin = "get_user"
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil || userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	errorOrigin = "parse_notification_id"
	notificationID, err := strconv.Atoi(r.URL.Query().Get("notificationId"))
	if err != nil {
		http.Error(w, "Invalid notification ID", http.StatusBadRequest)
		return
	}

	errorOrigin = "decode_request"
	var request struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	errorOrigin = "get_notification"
	notification, err := services.GetNotificationByID(notificationID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Notification not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	errorOrigin = "check_ownership"
	if notification.UserID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	errorOrigin = "check_sender"
	if notification.FromUserID == nil {
		http.Error(w, "Invalid notification", http.StatusBadRequest)
		return
	}
	followerID := *notification.FromUserID

	errorOrigin = "update_follow_status"
	if err := services.UpdateFollowStatus(followerID, userID, request.Action); err != nil {
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}

	errorOrigin = "delete_notification"
	if err := services.DeleteNotification(notificationID); err != nil {
		log.Printf("Failed to delete notification: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Follow request " + request.Action + "ed",
	})
}

func CreateNotification(w http.ResponseWriter, r *http.Request) {
	var notif models.Notification

	// Parse JSON body into notif
	if err := json.NewDecoder(r.Body).Decode(&notif); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if notif.UserID == 0 || notif.Type == "" {
		http.Error(w, "Missing required fields (user_id, type)", http.StatusBadRequest)
		return
	}

	// Set timestamp if not already set (optional, service already does this)
	notif.CreatedAt = time.Now().UTC()

	// Call the service
	if err := services.CreateNotification(notif); err != nil {
		http.Error(w, "Failed to create notification", http.StatusInternalServerError)
		return
	}
	go func() {
		websocket.GetHub().SendNotification(notif.UserID, notif)
	}()	

	// Success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Notification created successfully",
	})
}
