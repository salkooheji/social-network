package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"time"

	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"socialNetwork/pkg/utils"
	"socialNetwork/pkg/websocket"
)

// GetAllUsers retrieves all users except the current user
func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	currentUserID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	users, err := services.GetAllUsers(currentUserID)
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	// Return users in JSON format
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// CreateGroup creates a new group with the specified members
func CreateGroup(w http.ResponseWriter, r *http.Request) {
	creatorID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var groupData struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		MemberIds   []int  `json:"memberIds"`
	}

	// Parse incoming JSON body
	if err := json.NewDecoder(r.Body).Decode(&groupData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	groupID, err := services.CreateGroupWithMembers(
		creatorID,
		groupData.Name,
		groupData.Description,
		groupData.MemberIds,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// ✅ Prepare WebSocket payload for group creation
	payload := map[string]interface{}{
		"type": "group_created",
		"payload": map[string]interface{}{
			"id":          groupID,
			"name":        groupData.Name,
			"description": groupData.Description,
			"creatorId":   creatorID,
			"members":     groupData.MemberIds,
		},
	}

	data, _ := json.Marshal(payload)

	// ✅ Broadcast to all group members (including creator)
	hub := websocket.GetHub()
	hub.BroadcastToGroup(int(groupID), data)

	// Return group creation confirmation to HTTP client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Group created successfully",
		"id":      groupID,
	})
}

// InviteToGroup invites a user to a group
func InviteToGroup(w http.ResponseWriter, r *http.Request) {
	groupID, err := strconv.Atoi(r.URL.Query().Get("groupId"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	inviterID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Security: ensure inviter is a member of the group
	if err := ensureUserInGroup(inviterID, groupID); err != nil {
		http.Error(w, "Forbidden: "+err.Error(), http.StatusForbidden)
		return
	}

	var request struct {
		UserID int `json:"userId" binding:"required"`
	}

	// Parse incoming JSON body
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Verify inviter is group admin
	isAdmin, err := services.IsGroupAdmin(groupID, inviterID)
	if err != nil || !isAdmin {
		http.Error(w, "Only group admins can invite users", http.StatusForbidden)
		return
	}

	if err := services.InviteToGroup(groupID, inviterID, request.UserID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success message
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation sent successfully",
	})
}

// GetGroupMembers retrieves all members of a specific group
func GetGroupMembers(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Security check
	if err := ensureUserInGroup(userID, groupID); err != nil {
		http.Error(w, "Forbidden: "+err.Error(), http.StatusForbidden)
		return
	}

	members, err := services.GetGroupMembers(groupID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(members)
}

// GetGroupConversations retrieves the list of conversations for the current user's groups
func GetGroupConversations(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	groups, err := services.GetGroupConversations(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Add member count to each group
	type GroupConvWithCount struct {
		models.Conversation
		MemberCount int `json:"memberCount"`
	}

	var result []GroupConvWithCount
	for _, group := range groups {
		members, err := services.GetGroupMembers(group.ID)
		if err != nil {
			// Log error but continue
			log.Printf("Error fetching members for group %d: %v", group.ID, err)
			result = append(result, GroupConvWithCount{
				Conversation: group,
				MemberCount:  0,
			})
			continue
		}

		result = append(result, GroupConvWithCount{
			Conversation: group,
			MemberCount:  len(members),
		})
	}

	// Return group conversations
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetGroupDetails retrieves the details of a specific group
func GetGroupDetail(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Security check
	if err := ensureUserInGroup(userID, groupID); err != nil {
		http.Error(w, "Forbidden: "+err.Error(), http.StatusForbidden)
		return
	}

	group, err := services.GetGroupDetails(groupID)
	if err != nil {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	// Return group details
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(group)
}

// GetGroupMessages retrieves all messages for a specific group
func GetGroupMessages(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Security check
	if err := ensureUserInGroup(userID, groupID); err != nil {
		http.Error(w, "Forbidden: "+err.Error(), http.StatusForbidden)
		return
	}

	// ✅ Fetch regular messages
	messages, err := services.GetGroupMessages(groupID)
	if err != nil {
		http.Error(w, "Failed to fetch messages", http.StatusInternalServerError)
		return
	}

	// ✅ Fetch group events
	events, err := services.GetGroupEvents(groupID)
	if err != nil {
		http.Error(w, "Failed to fetch events", http.StatusInternalServerError)
		return
	}

	// ✅ Convert events to message-like objects
	for _, ev := range events {
		messages = append(messages, models.Message{
			ID:        -1,
			GroupID:   &ev.GroupID,
			SenderID:  ev.CreatorID,
			Content:   "📅 " + ev.Title + " at " + ev.EventTime.Format("02/01/2006, 15:04"),
			CreatedAt: ev.CreatedAt,
			IsEvent:   true,
			Event: &models.Event{
				Title:       ev.Title,
				Description: ev.Description,
				EventTime:   ev.EventTime,
			},
		})
	}

	// ✅ Sort all by CreatedAt
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].CreatedAt.Before(messages[j].CreatedAt)
	})

	// ✅ Respond
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func GetUserGroups(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	groups, err := services.GetUserGroups(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch groups: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func UpdateGroupMembers(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Security check
	if err := ensureUserInGroup(userID, groupID); err != nil {
		http.Error(w, "Forbidden: "+err.Error(), http.StatusForbidden)
		return
	}

	var payload struct {
		Add    []int `json:"add"`
		Remove []int `json:"remove"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Run the update logic
	err = services.UpdateGroupMembers(userID, groupID, payload.Add, payload.Remove)
	if err != nil {
		log.Printf("UpdateGroupMembers error: %v", err)
		http.Error(w, "Failed to update group members: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Get group info for WebSocket notification
	group, err := services.GetGroupDetails(groupID)
	if err != nil {
		log.Printf("Failed to get group details for WS notification: %v", err)
	} else {
		// Send WebSocket notification to all group members
		members, err := services.GetGroupMembers(groupID)
		if err != nil {
			log.Printf("Failed to get group members for WS notification: %v", err)
		} else {
			// Prepare WebSocket payload
			wsPayload := map[string]interface{}{
				"type": "group_members_updated",
				"payload": map[string]interface{}{
					"groupId":   groupID,
					"groupName": group.Name,
					"added":     payload.Add,
					"removed":   payload.Remove,
					"actorId":   userID,
				},
			}

			data, err := json.Marshal(wsPayload)
			if err != nil {
				log.Printf("Failed to marshal WS payload: %v", err)
			} else {
				// Broadcast to all group members
				hub := websocket.GetHub()
				for _, member := range members {
					hub.SendToUser(member.ID, data)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Group members updated successfully",
	})
}

func ensureUserInGroup(userID, groupID int) error {
	isMember, err := services.IsGroupMember(groupID, userID)
	if err != nil {
		return err
	}
	if !isMember {
		return errors.New("user is not a member of this group")
	}
	return nil
}

func CreateGroupWithInvitations(w http.ResponseWriter, r *http.Request) {
	creatorID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var groupData struct {
		Name           string `json:"name"`
		Description    string `json:"description"`
		InvitedUserIds []int  `json:"invitedUserIds"`
		IsPublic       bool   `json:"isPublic"`
	}

	if err := json.NewDecoder(r.Body).Decode(&groupData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

    // For public groups, don't create invitations - add users directly
    if groupData.IsPublic {
        groupID, err := services.CreatePublicGroupWithMembers(
            creatorID,
            groupData.Name,
            groupData.Description,
            groupData.InvitedUserIds,
        )
        
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "message": "Public group created successfully",
            "id":      groupID,
        })
        return
    }

    // For private groups, use the existing logic with invitations
    groupID, err := services.CreateGroupWithInvitations(
        creatorID,
        groupData.Name,
        groupData.Description,
        groupData.InvitedUserIds,
        groupData.IsPublic,
    )

    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    gid := int(groupID)
    creator, _ := services.GetUserByID(creatorID)

    for _, invitedID := range groupData.InvitedUserIds {
        notif := models.Notification{
            UserID:     invitedID,
            FromUserID: &creatorID,
            GroupID:    &gid,
            Type:       "group_invite",
            Content:    fmt.Sprintf("%s %s invited you to join the group %s",
                            creator.FirstName, creator.LastName, groupData.Name),
            CreatedAt:  time.Now(),
            Sender:     *creator,
        }

        if err := services.CreateNotification(notif); err != nil {
            log.Printf("Failed to create group invite notification for user %d: %v", invitedID, err)
            continue
        }

        hub := websocket.GetHub()
        hub.SendNotification(invitedID, notif)
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "message": "Group created with invitations sent",
        "id":      groupID,
    })
}

func RequestToJoinGroup(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Create join request in DB
	joinRequestID, err := services.RequestToJoinGroup(groupID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Fetch requesting user info
	user, err := services.GetUserByID(userID)
	if err != nil {
		log.Printf("Failed to fetch requesting user: %v", err)
		user = &models.User{ID: userID, FirstName: "Unknown", LastName: "", Avatar: ""}
	}

	// Fetch group creator info
	creator, err := services.GetGroupCreator(groupID)
	if err != nil {
		log.Printf("Failed to fetch group creator: %v", err)
	} else {
		// Create a notification that matches the API format
		notification := map[string]interface{}{
			"id":           joinRequestID, // Use the actual request ID
			"user_id":      creator.ID,    // The recipient of the notification
			"from_user_id": userID,        // The sender of the request
			"group_id":     groupID,
			"type":         "group_join_request",
			"content":      "requested to join your group",
			"is_read":      false,
			"created_at":   time.Now().Format(time.RFC3339),
			"firstName":    user.FirstName, // Include sender info directly
			"lastName":     user.LastName,
			"avatar":       user.Avatar,
			"request_id":   joinRequestID, // Include request ID for frontend
		}

		// Prepare WS notification payload
		payload := map[string]interface{}{
			"type":    "notification",
			"payload": notification,
		}

		log.Printf("Sending join request notification: %+v\n", payload)
		msgBytes, err := json.Marshal(payload)
		if err != nil {
			log.Printf("Failed to marshal WS message: %v", err)
		} else {
			websocket.GetHub().SendToUser(creator.ID, msgBytes)
		}
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":   "Join request sent successfully",
		"requestId": joinRequestID,
	})
}

func GetGroupInvites(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	invitations, err := services.GetGroupInvites(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(invitations)
}

func RespondToGroupInvite(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var request struct {
		InviteID int  `json:"inviteId"`
		Accept   bool `json:"accept"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Println(request)

	err = services.RespondToGroupInvite(request.InviteID, userID, request.Accept)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	action := "declined"
	if request.Accept {
		action = "accepted"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation " + action + " successfully",
	})
}

func GetGroupJoinRequests(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Verify user is group creator
	isCreator, err := services.IsGroupCreator(groupID, userID)
	if err != nil || !isCreator {
		http.Error(w, "Only group creator can view join requests", http.StatusForbidden)
		return
	}

	requests, err := services.GetGroupJoinRequests(groupID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(requests)
}

func RespondToJoinRequest(w http.ResponseWriter, r *http.Request, groupID int) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var request struct {
		RequestID int  `json:"requestId"`
		Approve   bool `json:"approve"`
	}
	log.Println("IN THE RESPOND")
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Println(request)

	err = services.RespondToJoinRequest(request.RequestID, groupID, userID, request.Approve)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	action := "rejected"
	if request.Approve {
		action = "approved"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Join request " + action + " successfully",
	})
}

func GetPublicGroups(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	groups, err := services.GetPublicGroups(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}
func BrowsePublicGroups(w http.ResponseWriter, r *http.Request) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    groups, err := services.BrowsePublicGroups(userID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(groups)
}

func JoinPublicGroup(w http.ResponseWriter, r *http.Request) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    var request struct {
        GroupID int `json:"groupId"`
    }

    if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    err = services.JoinPublicGroup(request.GroupID, userID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Successfully joined group",
    })
}
// LeaveGroup allows a user to leave a group
func LeaveGroup(w http.ResponseWriter, r *http.Request, groupID int) {
    userID, err := utils.GetUserIDFromContext(r)
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    err = services.LeaveGroup(groupID, userID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Successfully left the group",
    })
}