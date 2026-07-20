package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"socialNetwork/pkg/utils"
	"socialNetwork/pkg/websocket"
)

// FollowUser handles following a user.
func FollowUser(w http.ResponseWriter, r *http.Request, userID int) {
	followerID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := services.FollowUser(followerID, userID); err != nil {
		http.Error(w, fmt.Sprintf("Failed to follow user: %v", err), http.StatusInternalServerError)
		return
	}
	follower, _ := services.GetUserByID(followerID)

	// Build notification object
	notif := models.Notification{
		Type:      "follow_request",
		UserID:    userID,       // who receives it
		FromUserID: &followerID, // who triggered it
		Sender:    *follower,     // optional, if your frontend expects sender object
		CreatedAt: time.Now(),
	}

	// Push via WebSocket
	websocket.GetHub().SendNotification(userID, notif)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Follow request sent"})
}

// UnfollowUser handles unfollowing a user.
func UnfollowUser(w http.ResponseWriter, r *http.Request, userID int) {
	// Get the current user ID from context
	currentUserID , err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	err = services.UnfollowUser(currentUserID, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to unfollow user: %v", err), http.StatusInternalServerError)
		return
	}

	// Respond with success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Unfollowed successfully"})
}

// GetFollowers retrieves all followers of a user.
func GetFollowers(w http.ResponseWriter, r *http.Request, userID int) {
	// Fetch followers
	followers, err := services.GetFollowers(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch followers: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(followers)
}

func GetFollowing(w http.ResponseWriter, r *http.Request, userID int) {
	// Fetch following
	following, err := services.GetFollowing(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch following: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(following)
}


// GetPendingRequests retrieves all pending follow requests for the current user.
func GetPendingRequests(w http.ResponseWriter, r *http.Request) {
	// Get the current user ID from the context
	userID , err := utils.GetUserIDFromContext(r)
if err != nil {
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
	return
}

	// Call the service to fetch pending follow requests
	requests, err := services.GetPendingFollowRequests(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch pending requests: %v", err), http.StatusInternalServerError)
		return
	}

	// Respond with the list of pending requests
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(requests)
}

// RespondToRequest handles accepting or rejecting a follow request.
func RespondToFollowRequest(w http.ResponseWriter, r *http.Request, notificationID int) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    var req struct {
        Action string `json:"action"` // "accept" or "reject"
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    notification, err := services.GetNotificationByID(notificationID)
    if err != nil {
        http.Error(w, "Notification not found", http.StatusNotFound)
        return
    }
    if notification.UserID != userID || notification.FromUserID == nil {
        http.Error(w, "Forbidden or invalid notification", http.StatusForbidden)
        return
    }

    // Use the updated service function
    if err := services.UpdateFollowStatus(*notification.FromUserID, userID, req.Action); err != nil {
        http.Error(w, "Failed to update follow status", http.StatusInternalServerError)
        return
    }

    _ = services.DeleteNotification(notificationID)

    json.NewEncoder(w).Encode(map[string]string{
        "status":  "success",
        "message": fmt.Sprintf("Follow request %sed", req.Action),
    })
}


// GetUserPosts retrieves all posts from a user.
func GetUserPosts(w http.ResponseWriter, r *http.Request, userID int) {
	// Call the service to fetch posts by user ID
	posts, err := services.GetPostsByUser(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch posts: %v", err), http.StatusInternalServerError)
		return
	}

	// Respond with the user's posts
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// GetUserProfile retrieves the profile information of a user.
func GetUserProfile(w http.ResponseWriter, r *http.Request, userID int) {
	user, err := services.GetUserByID(userID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, "Server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// CheckFollowStatus checks if the current user follows the target user.
func CheckFollowStatus(w http.ResponseWriter, r *http.Request, userID int) {
	// Get the current user ID from context
	currentUserID , err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Call the service to check the follow status
	status, err := services.CheckFollowStatus(currentUserID, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	// Respond with the follow status
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": status})
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
    // Get user ID from context
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        fmt.Println("⚠️ UpdateProfile: failed to get userID from context:", err)
        http.Error(w, "Could not retrieve user ID", http.StatusUnauthorized)
        return
    }
    fmt.Printf("🔑 UpdateProfile: userID = %d\n", userID)

    // Temporarily read DOB as string to avoid decode errors on ""
    var payload struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		DobStr    string `json:"dob"`
		Nickname  string `json:"nickname"`
		AboutMe   string `json:"about_me"`
		Avatar    string `json:"avatar"`     // new
		IsPublic  *bool  `json:"is_public"` // pointer so we can detect if sent
	}	

    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        fmt.Println("⚠️ UpdateProfile: JSON decode error:", err)
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }
    fmt.Printf("📥 UpdateProfile: received payload: %+v\n", payload)

    // Parse DOB only if provided
    var dob time.Time
    if payload.DobStr != "" {
        dob, err = time.Parse("2006-01-02", payload.DobStr)
        if err != nil {
            fmt.Println("⚠️ UpdateProfile: DOB parse error:", err)
            http.Error(w, "Invalid date format for dob", http.StatusBadRequest)
            return
        }
    }

    // Build the user model for update
    user := &models.User{
		ID:        userID,
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Dob:       dob,
		Nickname:  payload.Nickname,
		AboutMe:   payload.AboutMe,
	}
	
	if payload.Avatar != "" {
		user.Avatar = payload.Avatar
	}
	
	if payload.IsPublic != nil {
		user.IsPublic = *payload.IsPublic
	}
	
    // Persist changes
    if err := services.UpdateUserProfile(user); err != nil {
        fmt.Println("❌ UpdateProfile: service.UpdateUserProfile error:", err)
        http.Error(w, "Error updating profile", http.StatusInternalServerError)
        return
    }
    fmt.Println("✅ UpdateProfile: database update succeeded")

    // Respond with success message
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Profile updated successfully",
    })
}

func GetOnlineUsers(w http.ResponseWriter, r *http.Request) {
	_, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	hub := websocket.GetHub()
	onlineUsers := hub.GetOnlineUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"onlineUsers": onlineUsers,
	})
}

func CheckUserOnlineStatus(w http.ResponseWriter, r *http.Request) {
	_, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID, err := strconv.Atoi(r.URL.Query().Get("userId"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	hub := websocket.GetHub()
	isOnline := hub.IsUserOnline(userID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"userId": userID,
		"isOnline": isOnline,
	})
}
// GetCloseFriends retrieves the current user's close friends list
func GetCloseFriends(w http.ResponseWriter, r *http.Request) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    closeFriends, err := services.GetCloseFriends(userID)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to fetch close friends: %v", err), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(closeFriends)
}

// UpdateCloseFriends updates the user's close friends list
func UpdateCloseFriends(w http.ResponseWriter, r *http.Request) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    var request struct {
        CloseFriends []int `json:"closeFriends"`
    }

    if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    if err := services.UpdateCloseFriends(userID, request.CloseFriends); err != nil {
        http.Error(w, fmt.Sprintf("Failed to update close friends: %v", err), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Close friends list updated successfully"})
}