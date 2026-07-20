package controllers

import (
	"encoding/json"
	"fmt"

	"net/http"
	"strconv"
	"strings"
	"time"

	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"socialNetwork/pkg/utils"
)

// CreatePost handles the creation of a new post.
func CreatePost(w http.ResponseWriter, r *http.Request) {
    // Get user ID from context (JWT, session, etc.)
    userID , err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Define the postRequest struct to bind incoming JSON request body
    type postRequest struct {
		Content        string `json:"content" binding:"required"`
		Privacy        string `json:"privacy"`
		Image          string `json:"image"`
		GroupID        *int   `json:"groupId,omitempty"`
		IsCloseFriends bool   `json:"isCloseFriends"` // Add this field
		RecipientIDs   []int  `json:"recipientIDs,omitempty"` // Add this field too
	}	

    var req postRequest
    decoder := json.NewDecoder(r.Body)
    if err := decoder.Decode(&req); err != nil {
        http.Error(w, fmt.Sprintf("Invalid request format: %v", err), http.StatusBadRequest)
        return
    }

    // Set default privacy if not provided
    if req.Privacy == "" {
        req.Privacy = "public"
    }

    // Validate privacy
    validPrivacy := map[string]bool{"public": true, "private": true, "almost_private": true}
    if !validPrivacy[req.Privacy] {
        http.Error(w, "Invalid privacy value. Valid values are: public, private, almost_private", http.StatusBadRequest)
        return
    }

    // Validate image if present
    if req.Image != "" && !strings.HasPrefix(req.Image, "data:image/") {
        http.Error(w, "Invalid image format. Expected: data:image/[type];base64,...", http.StatusBadRequest)
        return
    }

    // If posting to a group, validate membership
    if req.GroupID != nil {
        isMember, err := services.IsUserInGroup(userID, *req.GroupID)
        if err != nil {
            http.Error(w, fmt.Sprintf("Failed to check group membership: %v", err), http.StatusInternalServerError)
            return
        }
        if !isMember {
            http.Error(w, "Not a member of the target group", http.StatusForbidden)
            return
        }
    }

    // Create post object
    post := models.Post{
		UserID:         userID,
		Content:        req.Content,
		Image:          req.Image,
		Privacy:        req.Privacy,
		GroupID:        req.GroupID,
		IsCloseFriends: req.IsCloseFriends, // Set this field
		CreatedAt:      time.Now(),
	}

    // Save the post to the database (recipientIDs still empty here)
    if err := services.CreatePost(&post, []int{}); err != nil {
        http.Error(w, fmt.Sprintf("Failed to save post: %v", err), http.StatusInternalServerError)
        return
    }

    // Respond with success and the created post
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "message": "Post created successfully",
        "post":    post,
    })
}

// GetPosts retrieves all posts for a user.
func GetPosts(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (JWT, session, etc.)
	userID , err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Fetch posts from the service layer
	posts, err := services.GetPostsForUser(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch posts: %v", err), http.StatusInternalServerError)
		return
	}

	// Respond with the posts
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// AddComment handles comment creation (same approach as CreatePost)
func AddComment(w http.ResponseWriter, r *http.Request, postID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Use the same request structure as posts
	var req struct {
		Content string `json:"content"`
		Image   string `json:"image"`
	}
	
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Validate that we have either content or image (same as post validation)
	if strings.TrimSpace(req.Content) == "" && req.Image == "" {
		http.Error(w, "Comment content or image is required", http.StatusBadRequest)
		return
	}

	// Validate image if present (same as post validation)
	if req.Image != "" && !strings.HasPrefix(req.Image, "data:image/") {
		http.Error(w, "Invalid image format. Expected: data:image/[type];base64,...", http.StatusBadRequest)
		return
	}

	commentID, err := services.AddCommentWithImage(postID, userID, req.Content, req.Image)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to add comment: %v", err), http.StatusInternalServerError)
		return
	}

	newComment, err := services.GetCommentWithUser(commentID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to add comment: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newComment)
}

// GetComments retrieves all comments for a post.
func GetComments(w http.ResponseWriter, r *http.Request, postID int) {
	comments, err := services.GetCommentsForPost(postID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch comments: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}
func CreateGroupPost(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract groupId from URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.Atoi(parts[3])
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	// Check if user is a member of the group
	isMember, err := services.IsUserInGroup(userID, groupID)
	if err != nil {
		http.Error(w, "Failed to check group membership", http.StatusInternalServerError)
		return
	}
	if !isMember {
		http.Error(w, "You are not a member of this group", http.StatusForbidden)
		return
	}

	// Parse request body
	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		http.Error(w, "Content cannot be empty", http.StatusBadRequest)
		return
	}

	// Create group post
	post := models.GroupPost{
		GroupID:   groupID,
		UserID:    userID,
		Content:   req.Content,
		CreatedAt: time.Now(),
	}
	id, err := services.CreateGroupPost(&post)
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	// Respond with created post ID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id})
}
func GetCloseFriendsPosts(w http.ResponseWriter, r *http.Request) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    posts, err := services.GetCloseFriendsPosts(userID)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to fetch close friends posts: %v", err), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(posts)
}