package routes

import (
	"net/http"
	"strconv"
	"strings"

	"socialNetwork/pkg/controllers"
	"socialNetwork/pkg/middleware"
)

// SetupRoutes mounts all HTTP endpoints and sub-routers.
func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// --- Auth ---
	mux.HandleFunc("/auth/register", controllers.Register)
	mux.HandleFunc("/auth/login", controllers.Login)
	mux.HandleFunc("/auth/me", middleware.AuthMiddleware(controllers.GetCurrentUser))
	mux.HandleFunc("/auth/logout", middleware.AuthMiddleware(controllers.Logout))

	// --- API subrouter under /api ---
	api := http.NewServeMux()

	// --- Users ---
	api.HandleFunc("/user/online", middleware.AuthMiddleware(controllers.GetOnlineUsers))
	api.HandleFunc("/user/online/check", middleware.AuthMiddleware(controllers.CheckUserOnlineStatus))
	api.HandleFunc("/user/all", middleware.AuthMiddleware(controllers.GetAllUsers))
	api.HandleFunc("/user/groups", middleware.AuthMiddleware(controllers.GetUserGroups))
	api.HandleFunc("/user/profile", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			controllers.GetCurrentUser(w, r)
		case http.MethodPut:
			controllers.UpdateProfile(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	api.HandleFunc("/user/", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			controllers.UpdateProfile(w, r)
			return
		}
		handleUserRoutes(w, r)
	}))

	// --- Posts ---
	api.HandleFunc("/posts", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			controllers.GetPosts(w, r)
		case http.MethodPost:
			controllers.CreatePost(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	api.HandleFunc("/posts/", middleware.AuthMiddleware(handlePostRoutes))

	// --- Close Friends ---
	api.HandleFunc("/user/close-friends", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			controllers.GetCloseFriends(w, r)
		case http.MethodPut:
			controllers.UpdateCloseFriends(w, r)
		default:
			http.NotFound(w, r)
		}
	}))

	// --- Close Friends Feed ---
	api.HandleFunc("/posts/close-friends", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			controllers.GetCloseFriendsPosts(w, r)
			return
		}
		http.NotFound(w, r)
	}))

	// --- Groups ---
	api.HandleFunc("/groups", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			controllers.CreateGroupWithInvitations(w, r)
			return
		}
		controllers.GetGroupConversations(w, r)
	}))
	api.HandleFunc("/groups/invites", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			controllers.GetGroupInvites(w, r)
		case http.MethodPost:
			controllers.RespondToGroupInvite(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	api.HandleFunc("/groups/public", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			controllers.GetPublicGroups(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	api.HandleFunc("/groups/browse", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			controllers.BrowsePublicGroups(w, r)
			return
		}
		if r.Method == http.MethodPost {
			controllers.JoinPublicGroup(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	api.HandleFunc("/groups/", middleware.AuthMiddleware(handleGroupRoutes))

	// --- Messages ---
	api.HandleFunc("/messages", middleware.AuthMiddleware(controllers.SendMessage))
	api.HandleFunc("/messages/conversations", middleware.AuthMiddleware(controllers.GetConversations))
	api.HandleFunc("/messages/private/", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Path: /messages/private/{id}
		segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(segments) == 3 && segments[1] == "private" {
			receiverID, err := strconv.Atoi(segments[2])
			if err != nil {
				http.Error(w, "Invalid receiver ID", http.StatusBadRequest)
				return
			}
			controllers.GetPrivateMessages(w, r, receiverID)
			return
		}
		http.NotFound(w, r)
	}))

	// --- Notifications ---
	api.HandleFunc("/notifications", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			controllers.GetNotifications(w, r)
		case http.MethodPost:
			controllers.CreateNotification(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	api.HandleFunc("/notifications/", middleware.AuthMiddleware(handleNotificationRoutes))

	// Mount /api/*
	mux.Handle("/api/", http.StripPrefix("/api", api))

	return mux
}

// ------------------------ helpers ------------------------

func handleUserRoutes(w http.ResponseWriter, r *http.Request) {
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(segments) < 2 || segments[0] != "user" {
		http.NotFound(w, r)
		return
	}

	userID, err := strconv.Atoi(segments[1])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	switch {
	case len(segments) == 2 && r.Method == http.MethodGet:
		controllers.GetUserProfile(w, r, userID)
	case len(segments) == 3 && segments[2] == "follow" && r.Method == http.MethodPost:
		controllers.FollowUser(w, r, userID)
	case len(segments) == 3 && segments[2] == "unfollow" && r.Method == http.MethodPost:
		controllers.UnfollowUser(w, r, userID)
	case len(segments) == 3 && segments[2] == "followers" && r.Method == http.MethodGet:
		controllers.GetFollowers(w, r, userID)
	case len(segments) == 3 && segments[2] == "following" && r.Method == http.MethodGet:
		controllers.GetFollowing(w, r, userID)
	case len(segments) == 3 && segments[2] == "follow-status" && r.Method == http.MethodGet:
		controllers.CheckFollowStatus(w, r, userID)
	case len(segments) == 3 && segments[2] == "posts" && r.Method == http.MethodGet:
		controllers.GetUserPosts(w, r, userID)
	default:
		http.NotFound(w, r)
	}
}

func handlePostRoutes(w http.ResponseWriter, r *http.Request) {
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(segments) == 3 && segments[0] == "posts" && segments[2] == "comments" {
		postID, err := strconv.Atoi(segments[1])
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			controllers.GetComments(w, r, postID)
		case http.MethodPost:
			controllers.AddComment(w, r, postID) // Always use JSON approach
		default:
			http.NotFound(w, r)
		}
		return
	}
	http.NotFound(w, r)
}

func handleGroupRoutes(w http.ResponseWriter, r *http.Request) {
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(segments) == 2 && segments[0] == "groups" && segments[1] == "conversations" && r.Method == http.MethodGet {
		controllers.GetGroupConversations(w, r)
		return
	}

	if len(segments) < 2 || segments[0] != "groups" {
		http.NotFound(w, r)
		return
	}

	groupID, err := strconv.Atoi(segments[1])
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	switch {
	case len(segments) == 2 && r.Method == http.MethodGet:
		controllers.GetGroupDetail(w, r, groupID)
	case len(segments) == 3 && segments[2] == "members" && r.Method == http.MethodPost:
		controllers.UpdateGroupMembers(w, r, groupID)
	case len(segments) == 3 && segments[2] == "members" && r.Method == http.MethodGet:
		controllers.GetGroupMembers(w, r, groupID)
	case len(segments) == 3 && segments[2] == "messages" && r.Method == http.MethodGet:
		controllers.GetGroupMessages(w, r, groupID)
	case len(segments) == 3 && segments[2] == "events" && r.Method == http.MethodGet:
		controllers.GetGroupEvents(w, r, groupID)
	case len(segments) == 3 && segments[2] == "events" && r.Method == http.MethodPost:
		controllers.CreateEvent(w, r,groupID)
	case len(segments) == 3 && segments[2] == "request" && r.Method == http.MethodPost:
		controllers.RequestToJoinGroup(w, r, groupID)
	case len(segments) == 3 && segments[2] == "requests" && r.Method == http.MethodGet:
		controllers.GetGroupJoinRequests(w, r, groupID)
	case len(segments) == 3 && segments[2] == "respond-request" && r.Method == http.MethodPost:
		controllers.RespondToJoinRequest(w, r, groupID)
	case len(segments) == 3 && segments[2] == "leave" && r.Method == http.MethodDelete:
		controllers.LeaveGroup(w, r, groupID)
	case len(segments) == 4 && segments[2] == "events" && segments[3] == "respond" && r.Method == http.MethodPost:
		controllers.RespondToEvent(w, r)
	case len(segments) == 4 && segments[2] == "events" && r.Method == http.MethodGet:
		eventID, err := strconv.Atoi(segments[3])
		if err != nil {
			http.Error(w, "Invalid event ID", http.StatusBadRequest)
			return
		}
		controllers.GetEvent(w, r, eventID)
	default:
		http.NotFound(w, r)
	}
}

func handleNotificationRoutes(w http.ResponseWriter, r *http.Request) {
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(segments) == 2 && segments[1] == "unread-count" && r.Method == http.MethodGet {
		controllers.GetNotifications(w, r)
		return
	}

	id, err := strconv.Atoi(segments[1])
	if err != nil {
		http.Error(w, "Invalid notification ID", http.StatusBadRequest)
		return
	}

	switch {
	case len(segments) == 3 && segments[2] == "read" && r.Method == http.MethodPut:
		controllers.MarkNotificationAsRead(w, r, id)
	case len(segments) == 3 && segments[2] == "follow" && r.Method == http.MethodPost:
		controllers.RespondToFollowRequest(w, r, id)
	default:
		http.NotFound(w, r)
	}
}
