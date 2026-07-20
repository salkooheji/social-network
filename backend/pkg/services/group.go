package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
	"strings"
	"time"
)

func GetAllUsers(currentUserID int) ([]models.User, error) {
	query := `
		SELECT id, first_name, last_name, avatar
		FROM users 
		WHERE id != ?
		ORDER BY first_name, last_name
	`
	rows, err := db.DB.Query(query, currentUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Avatar); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func CreateGroupWithMembers(creatorID int, name, description string, memberIDs []int) (int64, error) {
    if name == "" {
        return 0, errors.New("group name is required")
    }
    if len(memberIDs) < 1 {
        return 0, errors.New("at least one member is required")
    }

    tx, err := db.DB.Begin()
    if err != nil {
        return 0, err
    }
    defer tx.Rollback()

    // Create group
    groupRes, err := tx.Exec(`
        INSERT INTO groups (name, description, creator_id) 
        VALUES (?, ?, ?)
    `, name, description, creatorID)
    if err != nil {
        return 0, err
    }

    groupID, err := groupRes.LastInsertId()
    if err != nil {
        return 0, err
    }

    // Add creator as member
    if _, err := tx.Exec(`
        INSERT INTO group_members (group_id, user_id, status) 
        VALUES (?, ?, 'accepted')
    `, groupID, creatorID); err != nil {
        return 0, err
    }

    // Add other members using bulk insert
    if len(memberIDs) > 0 {
        valueStrings := make([]string, 0, len(memberIDs))
        valueArgs := make([]interface{}, 0, len(memberIDs)*2)
        
        for _, userID := range memberIDs {
            if userID == creatorID {
                continue
            }
            valueStrings = append(valueStrings, "(?, ?, 'accepted')")
            valueArgs = append(valueArgs, groupID, userID)
        }
        
        if len(valueStrings) > 0 {
            stmt := fmt.Sprintf(
                "INSERT INTO group_members (group_id, user_id, status) VALUES %s",
                strings.Join(valueStrings, ","),
            )
            
            _, err = tx.Exec(stmt, valueArgs...)
            if err != nil {
                return 0, fmt.Errorf("failed to add members: %v", err)
            }
        }
    }

    // Create welcome message
    if _, err := tx.Exec(`
        INSERT INTO messages (sender_id, group_id, content) 
        VALUES (?, ?, ?)
    `, creatorID, groupID, "Group created!"); err != nil {
        return 0, err
    }

    if err := tx.Commit(); err != nil {
        return 0, err
    }

    // Create notifications outside of transaction for better performance
    go func() {
        groupIDInt := int(groupID)
        for _, userID := range memberIDs {
            if userID == creatorID {
                continue
            }
            
            if err := CreateNotification(models.Notification{
                UserID:     userID,
                FromUserID: &creatorID,
                GroupID:    &groupIDInt,
                Type:       "group_invite",
                Content:    "added you to the group: " + name,
            }); err != nil {
                log.Printf("Failed to create group invite notification: %v", err)
            }
        }
    }()

    return groupID, nil
}
func CreatePublicGroupWithMembers(creatorID int, name, description string, memberIDs []int) (int64, error) {
    if name == "" {
        return 0, errors.New("group name is required")
    }

    tx, err := db.DB.Begin()
    if err != nil {
        return 0, err
    }
    defer tx.Rollback()

    // Create public group
    groupRes, err := tx.Exec(`
        INSERT INTO groups (name, description, creator_id, is_public) 
        VALUES (?, ?, ?, 1)
    `, name, description, creatorID)
    if err != nil {
        return 0, err
    }

    groupID, err := groupRes.LastInsertId()
    if err != nil {
        return 0, err
    }

    // Add creator as member
    if _, err := tx.Exec(`
        INSERT INTO group_members (group_id, user_id, status) 
        VALUES (?, ?, 'accepted')
    `, groupID, creatorID); err != nil {
        return 0, err
    }

    // Add other members using bulk insert
    if len(memberIDs) > 0 {
        valueStrings := make([]string, 0, len(memberIDs))
        valueArgs := make([]interface{}, 0, len(memberIDs)*2)
        
        for _, userID := range memberIDs {
            if userID == creatorID {
                continue
            }
            valueStrings = append(valueStrings, "(?, ?, 'accepted')")
            valueArgs = append(valueArgs, groupID, userID)
        }
        
        if len(valueStrings) > 0 {
            stmt := fmt.Sprintf(
                "INSERT INTO group_members (group_id, user_id, status) VALUES %s",
                strings.Join(valueStrings, ","),
            )
            
            _, err = tx.Exec(stmt, valueArgs...)
            if err != nil {
                return 0, fmt.Errorf("failed to add members: %v", err)
            }
        }
    }

    // Create welcome message
    if _, err := tx.Exec(`
        INSERT INTO messages (sender_id, group_id, content) 
        VALUES (?, ?, ?)
    `, creatorID, groupID, "Group created!"); err != nil {
        return 0, err
    }

    if err := tx.Commit(); err != nil {
        return 0, err
    }

    // Create notifications outside of transaction for better performance
    go func() {
        groupIDInt := int(groupID)
        for _, userID := range memberIDs {
            if userID == creatorID {
                continue
            }
            
            if err := CreateNotification(models.Notification{
                UserID:     userID,
                FromUserID: &creatorID,
                GroupID:    &groupIDInt,
                Type:       "group_added",
                Content:    "added you to the public group: " + name,
            }); err != nil {
                log.Printf("Failed to create group added notification: %v", err)
            }
        }
    }()

    return groupID, nil
}
func GetGroupConversations(userID int) ([]models.Conversation, error) {
	query := `
		SELECT 
			g.id AS conversation_id,
			g.name AS name,
			COALESCE(m.content, 'No messages yet') AS last_message,
			COALESCE(m.created_at, g.created_at) AS last_time,
			0 AS unread
		FROM groups g
		JOIN group_members gm ON g.id = gm.group_id
		LEFT JOIN (
			SELECT group_id, content, created_at
			FROM messages 
			WHERE id IN (
				SELECT MAX(id) 
				FROM messages 
				WHERE group_id IS NOT NULL 
				GROUP BY group_id
			)
		) m ON g.id = m.group_id
		WHERE gm.user_id = ? AND gm.status = 'accepted'
		ORDER BY last_time DESC
	`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []models.Conversation
	for rows.Next() {
		var conv models.Conversation
		var lastTimeStr string

		err := rows.Scan(
			&conv.ID,
			&conv.Name,
			&conv.LastMessage,
			&lastTimeStr,
			&conv.Unread,
		)
		if err != nil {
			return nil, err
		}

		conv.LastTime, err = time.Parse("2006-01-02 15:04:05", lastTimeStr)
		if err != nil {
			conv.LastTime = time.Now()
		}
		
		conv.IsGroup = true
		conversations = append(conversations, conv)
	}

	return conversations, nil
}

func GetGroupMemberIDs(groupID int) ([]int, error) {
	query := `
		SELECT user_id 
		FROM group_members 
		WHERE group_id = ? AND status = 'accepted'
	`
	rows, err := db.DB.Query(query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var memberIDs []int
	for rows.Next() {
		var userID int
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		memberIDs = append(memberIDs, userID)
	}

	return memberIDs, nil
}

func InviteToGroup(groupID, inviterID, inviteeID int) error {
	// Check if user is already in group
	var count int
	err := db.DB.QueryRow(`
		SELECT COUNT(*) 
		FROM group_members 
		WHERE group_id = ? AND user_id = ?`,
		groupID, inviteeID).Scan(&count)
	
	if err != nil {
		return err
	}
	
	if count > 0 {
		return errors.New("user is already in the group")
	}

	// Add invitation
	_, err = db.DB.Exec(`
		INSERT INTO group_members (group_id, user_id, status) 
		VALUES (?, ?, 'invited')`,
		groupID, inviteeID)
	if err != nil {
		return err
	}

	// Create notification for invitee
	if err := CreateNotification(models.Notification{
		UserID:     inviteeID,
		FromUserID: &inviterID,
		GroupID:    &groupID,
		Type:       "group_invite",
		Content:    "invited you to join a group",
	}); err != nil {
		log.Printf("Failed to create group invite notification: %v", err)
	}

	return nil
}

func GetGroupMembers(groupID int) ([]models.User, error) {
	query := `
		SELECT u.id, u.first_name, u.last_name, u.email, u.avatar 
		FROM users u
		JOIN group_members gm ON u.id = gm.user_id
		WHERE gm.group_id = ? AND gm.status = 'accepted'
	`
	rows, err := db.DB.Query(query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.Avatar,
		)
		if err != nil {
			return nil, err
		}
		members = append(members, user)
		fmt.Print(user.FirstName)
	}
	
	if err = rows.Err(); err != nil {
		return nil, err
	}
	
	return members, nil
}

func IsGroupAdmin(groupID, userID int) (bool, error) {
	query := `
		SELECT COUNT(*) 
		FROM groups 
		WHERE id = ? AND creator_id = ?`
	
	var count int
	err := db.DB.QueryRow(query, groupID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	
	return count > 0, nil
}

func IsGroupMember(groupID, userID int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM group_members 
			WHERE group_id = ? AND user_id = ? AND status = 'accepted'
		)
	`
	var exists bool
	err := db.DB.QueryRow(query, groupID, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func GetGroupDetails(groupID int) (*models.Group, error) {
    var group models.Group
    query := `SELECT id, name, description, creator_id, created_at FROM groups WHERE id = ?`
    err := db.DB.QueryRow(query, groupID).Scan(
        &group.ID,
        &group.Name,
        &group.Description,
        &group.CreatorID,
        &group.CreatedAt,
    )
    if err != nil {
        return nil, err
    }
    return &group, nil
}
// GetUserGroups returns groups the user is an accepted member of
func GetUserGroups(userID int) ([]models.Group, error) {
    query := `
        SELECT g.id, g.name, g.description, g.creator_id, g.created_at
        FROM groups g
        JOIN group_members gm ON g.id = gm.group_id
        WHERE gm.user_id = ? AND gm.status = 'accepted'
        ORDER BY g.name
    `
    rows, err := db.DB.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var groups []models.Group
    for rows.Next() {
        var g models.Group
        if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.CreatorID, &g.CreatedAt); err != nil {
            return nil, err
        }
        groups = append(groups, g)
    }
    return groups, nil
}

func UpdateGroupMembers(actorID, groupID int, add []int, remove []int) error {
    tx, err := db.DB.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Get group info (name, type, and creator)
    var groupName string
    var isPublic bool
    var creatorID int
    err = tx.QueryRow("SELECT name, is_public, creator_id FROM groups WHERE id = ?", groupID).Scan(&groupName, &isPublic, &creatorID)
    if err != nil {
        return fmt.Errorf("could not fetch group info: %w", err)
    }
    
    isOwner := actorID == creatorID
    if !isOwner && len(remove) > 0 {
        return fmt.Errorf("only the group owner can remove members")
    }
    // Handle removals with bulk operation
    if len(remove) > 0 {
        removePlaceholders := make([]string, len(remove))
        removeArgs := make([]interface{}, len(remove)+1)
        removeArgs[0] = groupID
        
        for i, userID := range remove {
            removePlaceholders[i] = "?"
            removeArgs[i+1] = userID
        }
        
        query := fmt.Sprintf(
            "DELETE FROM group_members WHERE group_id = ? AND user_id IN (%s)",
            strings.Join(removePlaceholders, ","),
        )
        
        _, err = tx.Exec(query, removeArgs...)
        if err != nil {
            return fmt.Errorf("removing users: %w", err)
        }
    }

    // Handle additions with bulk operation
    if len(add) > 0 {
        // Check which users are already members to avoid duplicates
        var existingMembers []int
        placeholders := make([]string, len(add))
        args := make([]interface{}, len(add)+1)
        args[0] = groupID
        
        for i, userID := range add {
            placeholders[i] = "?"
            args[i+1] = userID
        }
        
        query := fmt.Sprintf(
            "SELECT user_id FROM group_members WHERE group_id = ? AND user_id IN (%s)",
            strings.Join(placeholders, ","),
        )
        
        rows, err := tx.Query(query, args...)
        if err != nil {
            return fmt.Errorf("checking existing members: %w", err)
        }
        defer rows.Close()
        
        for rows.Next() {
            var id int
            if err := rows.Scan(&id); err != nil {
                return fmt.Errorf("scanning existing members: %w", err)
            }
            existingMembers = append(existingMembers, id)
        }
        
        // Filter out existing members
        usersToAdd := make([]int, 0)
        for _, userID := range add {
            if !contains(existingMembers, userID) {
                usersToAdd = append(usersToAdd, userID)
            }
        }
        
        // Add new members with appropriate status
        if len(usersToAdd) > 0 {
            valueStrings := make([]string, 0, len(usersToAdd))
            valueArgs := make([]interface{}, 0, len(usersToAdd)*3)
            
            for _, userID := range usersToAdd {
                status := "pending" // Default for private groups
                if isPublic {
                    status = "accepted" // Directly add for public groups
                }
                
                valueStrings = append(valueStrings, "(?, ?, ?)")
                valueArgs = append(valueArgs, groupID, userID, status)
            }
            
            stmt := fmt.Sprintf(
                "INSERT INTO group_members (group_id, user_id, status) VALUES %s",
                strings.Join(valueStrings, ","),
            )
            
            _, err = tx.Exec(stmt, valueArgs...)
            if err != nil {
                return fmt.Errorf("adding users: %w", err)
            }
            
            // For private groups, create invitations
            if !isPublic && len(usersToAdd) > 0 {
                invitationStrings := make([]string, 0, len(usersToAdd))
                invitationArgs := make([]interface{}, 0, len(usersToAdd)*4)
                
                for _, userID := range usersToAdd {
                    invitationStrings = append(invitationStrings, "(?, ?, ?, 'pending')")
                    invitationArgs = append(invitationArgs, groupID, actorID, userID)
                }
                
                stmt := fmt.Sprintf(
                    "INSERT INTO group_invitations (group_id, inviter_id, invitee_id, status) VALUES %s",
                    strings.Join(invitationStrings, ","),
                )
                
                _, err = tx.Exec(stmt, invitationArgs...)
                if err != nil {
                    log.Printf("Failed to create group invitations: %v", err)
                    // Continue despite error - don't fail the whole operation
                }
            }
        }
    }

    if err := tx.Commit(); err != nil {
        return err
    }

    // Create notifications (but don't send WebSocket notifications here)
    // The controller will handle WebSocket notifications
    for _, userID := range add {
        var notificationType, content string
        
        if isPublic {
            notificationType = "group_added"
            content = fmt.Sprintf("added you to the public group: %s", groupName)
        } else {
            notificationType = "group_invite"
            content = fmt.Sprintf("invited you to join the group: %s", groupName)
        }
        
        if err := CreateNotification(models.Notification{
            UserID:     userID,
            FromUserID: &actorID,
            GroupID:    &groupID,
            Type:       notificationType,
            Content:    content,
        }); err != nil {
            log.Printf("Failed to create notification for user %d: %v", userID, err)
        }
    }
    
    for _, userID := range remove {
        if err := CreateNotification(models.Notification{
            UserID:     userID,
            FromUserID: &actorID,
            GroupID:    &groupID,
            Type:       "group_remove",
            Content:    fmt.Sprintf("removed you from the group: %s", groupName),
        }); err != nil {
            log.Printf("Failed to create removal notification for user %d: %v", userID, err)
        }
    }

    return nil
}

// Helper function to check if a slice contains a value
func contains(slice []int, value int) bool {
    for _, v := range slice {
        if v == value {
            return true
        }
    }
    return false
}

// Add these new functions to the services
func CreateGroupWithInvitations(creatorID int, name, description string, invitedUserIds []int, isPublic bool) (int64, error) {
    if name == "" {
        return 0, errors.New("group name is required")
    }

    tx, err := db.DB.Begin()
    if err != nil {
        return 0, err
    }
    defer tx.Rollback()

    isPublicInt := 0
    if isPublic {
        isPublicInt = 1
    }

    // Create group
    groupRes, err := tx.Exec(`
        INSERT INTO groups (name, description, creator_id, is_public) 
        VALUES (?, ?, ?, ?)
    `, name, description, creatorID, isPublicInt)
    if err != nil {
        return 0, err
    }

    groupID, err := groupRes.LastInsertId()
    if err != nil {
        return 0, err
    }

    // Add creator as member
    if _, err := tx.Exec(`
        INSERT INTO group_members (group_id, user_id, status) 
        VALUES (?, ?, 'accepted')
    `, groupID, creatorID); err != nil {
        return 0, err
    }

    // Create invitations using bulk insert
    if len(invitedUserIds) > 0 {
        valueStrings := make([]string, 0, len(invitedUserIds))
        valueArgs := make([]interface{}, 0, len(invitedUserIds)*4)
        
        for _, userID := range invitedUserIds {
            if userID == creatorID {
                continue
            }
            valueStrings = append(valueStrings, "(?, ?, ?, 'pending')")
            valueArgs = append(valueArgs, groupID, creatorID, userID)
        }
        
        if len(valueStrings) > 0 {
            stmt := fmt.Sprintf(
                "INSERT INTO group_invitations (group_id, inviter_id, invitee_id, status) VALUES %s",
                strings.Join(valueStrings, ","),
            )
            
            _, err = tx.Exec(stmt, valueArgs...)
            if err != nil {
                return 0, fmt.Errorf("failed to invite users: %v", err)
            }
        }
    }

    // Create welcome message
    if _, err := tx.Exec(`
        INSERT INTO messages (sender_id, group_id, content) 
        VALUES (?, ?, ?)
    `, creatorID, groupID, "Group created!"); err != nil {
        return 0, err
    }

    if err := tx.Commit(); err != nil {
        return 0, err
    }

    // Create notifications outside of transaction for better performance
    go func() {
        groupIDInt := int(groupID)
        for _, userID := range invitedUserIds {
            if userID == creatorID {
                continue
            }
            
            if err := CreateNotification(models.Notification{
                UserID:     userID,
                FromUserID: &creatorID,
                GroupID:    &groupIDInt,
                Type:       "group_invite",
                Content:    "invited you to join the group: " + name,
            }); err != nil {
                log.Printf("Failed to create group invite notification: %v", err)
            }
        }
    }()

    return groupID, nil
}

func RequestToJoinGroup(groupID, userID int) (int64, error) {
    // Check if user is already a member
    isMember, err := IsGroupMember(groupID, userID)
    if err != nil {
        return 0, err
    }
    if isMember {
        return 0, errors.New("user is already a member of this group")
    }

    // Check if there's already a pending request
    var count int
    err = db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM group_join_requests 
        WHERE group_id = ? AND user_id = ? AND status = 'pending'
    `, groupID, userID).Scan(&count)
    
    if err != nil {
        return 0, err
    }
    
    if count > 0 {
        return 0, errors.New("already has a pending join request")
    }

    // Check if there's a pending invitation
    var invitationCount int
    err = db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM group_invitations 
        WHERE group_id = ? AND invitee_id = ? AND status = 'pending'
    `, groupID, userID).Scan(&invitationCount)
    
    if err != nil {
        return 0, err
    }
    
    if invitationCount > 0 {
        return 0, errors.New("already has a pending invitation to this group")
    }

    // Create join request
    res, err := db.DB.Exec(`
        INSERT INTO group_join_requests (group_id, user_id, status) 
        VALUES (?, ?, 'pending')`,
        groupID, userID)
    if err != nil {
        return 0, err
    }

    // Get the inserted join request ID
    joinRequestID, err := res.LastInsertId()
    if err != nil {
        return 0, err
    }

    // Get group creator to notify them
    var creatorID int
    err = db.DB.QueryRow(`
        SELECT creator_id 
        FROM groups 
        WHERE id = ?`,
        groupID).Scan(&creatorID)
    
    if err != nil {
        return 0, err
    }
    requestIDInt := int(joinRequestID)
    // Create notification for group creator
    if err := CreateNotification(models.Notification{
        UserID:     creatorID,
        FromUserID: &userID,
        GroupID:    &groupID,
        RequestID:  &requestIDInt, 
        Type:       "group_join_request",
        Content:    "requested to join your group",
    }); err != nil {
        log.Printf("Failed to create join request notification: %v", err)
    }

    return joinRequestID, nil
}


func GetGroupInvites(userID int) ([]models.GroupInvitation, error) {
    query := `
        SELECT gi.id, gi.group_id, gi.inviter_id, gi.status, gi.created_at,
               g.name as group_name, u.first_name, u.last_name
        FROM group_invitations gi
        JOIN groups g ON gi.group_id = g.id
        JOIN users u ON gi.inviter_id = u.id
        WHERE gi.invitee_id = ? AND gi.status = 'pending'
        ORDER BY gi.created_at DESC
    `
    rows, err := db.DB.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var invitations []models.GroupInvitation
    for rows.Next() {
        var inv models.GroupInvitation
        var inviterFirstName, inviterLastName, groupName string
        
        err := rows.Scan(
            &inv.ID,
            &inv.GroupID,
            &inv.InviterID,
            &inv.Status,
            &inv.CreatedAt,
            &groupName,
            &inviterFirstName,
            &inviterLastName,
        )
        if err != nil {
            return nil, err
        }
        
        inv.Group = models.Group{
            ID:   inv.GroupID,
            Name: groupName,
        }
        
        inv.Inviter = models.User{
            ID:        inv.InviterID,
            FirstName: inviterFirstName,
            LastName:  inviterLastName,
        }
        
        invitations = append(invitations, inv)
    }

    return invitations, nil
}

func RespondToGroupInvite(inviteID int, userID int, accept bool) error {
    // Load invitation, including inviter_id, and whether the group is public
    var inv models.GroupInvitation
    var isPublic bool
    var inviterID int

    err := db.DB.QueryRow(`
        SELECT gi.id, gi.group_id, gi.invitee_id, gi.inviter_id, gi.status, g.is_public
        FROM group_invitations gi
        JOIN groups g ON gi.group_id = g.id
        WHERE gi.id = ?
    `, inviteID).Scan(
        &inv.ID,
        &inv.GroupID,
        &inv.InviteeID,
        &inviterID,
        &inv.Status,
        &isPublic,
    )
    if err != nil {
        return err
    }
    inv.InviterID = inviterID

    // Authorization: only the invitee can respond
    if inv.InviteeID != userID {
        return errors.New("not authorized to respond to this invitation")
    }

    // Must be pending
    if inv.Status != "pending" {
        return errors.New("invitation has already been responded to")
    }

    // Public group: accept can be handled without a tx
    if isPublic && accept {
        // Idempotent membership add (avoids UNIQUE constraint crash)
        _, err = db.DB.Exec(`
            INSERT INTO group_members (group_id, user_id, status)
            VALUES (?, ?, 'accepted')
            ON CONFLICT(group_id, user_id) DO UPDATE SET status = 'accepted'
        `, inv.GroupID, userID)
        if err != nil {
            return err
        }

        // Mark invitation accepted
        _, err = db.DB.Exec(`
            UPDATE group_invitations
            SET status = 'accepted'
            WHERE id = ?
        `, inviteID)
        return err
    }

    // Private group path (or decline): do it in a transaction
    tx, err := db.DB.Begin()
    if err != nil {
        return err
    }
    defer func() {
        // Ensure rollback if not already committed
        _ = tx.Rollback()
    }()

    newStatus := "declined"
    if accept {
        newStatus = "accepted"

        // Idempotent membership add (UPSERT)
        if _, err = tx.Exec(`
            INSERT INTO group_members (group_id, user_id, status)
            VALUES (?, ?, 'accepted')
            ON CONFLICT(group_id, user_id) DO UPDATE SET status = 'accepted'
        `, inv.GroupID, userID); err != nil {
            return err
        }
    }

    if _, err = tx.Exec(`
        UPDATE group_invitations
        SET status = ?
        WHERE id = ?
    `, newStatus, inviteID); err != nil {
        return err
    }

    // Prepare notification for the inviter
    var groupName string
    if err = tx.QueryRow(`SELECT name FROM groups WHERE id = ?`, inv.GroupID).Scan(&groupName); err != nil {
        return err
    }

    if commitErr := tx.Commit(); commitErr != nil {
        return commitErr
    }

    // Notify inviter (outside tx)
    action := "declined"
    if accept {
        action = "accepted"
    }
    if err := CreateNotification(models.Notification{
        UserID:     inv.InviterID, // recipient = inviter
        FromUserID: &userID,       // actor = invitee who accepted/declined
        GroupID:    &inv.GroupID,
        Type:       "group_invite_response",
        Content:    action + " your invitation to join " + groupName,
    }); err != nil {
        log.Printf("Failed to create invitation response notification: %v", err)
    }

    return nil
}


func GetGroupJoinRequests(groupID int) ([]models.GroupJoinRequest, error) {
    query := `
        SELECT gjr.id, gjr.group_id, gjr.user_id, gjr.status, gjr.created_at,
               u.first_name, u.last_name, u.avatar
        FROM group_join_requests gjr
        JOIN users u ON gjr.user_id = u.id
        WHERE gjr.group_id = ? AND gjr.status = 'pending'
        ORDER BY gjr.created_at DESC
    `
    rows, err := db.DB.Query(query, groupID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var requests []models.GroupJoinRequest
    for rows.Next() {
        var req models.GroupJoinRequest
        var userFirstName, userLastName, userAvatar string
        
        err := rows.Scan(
            &req.ID,
            &req.GroupID,
            &req.UserID,
            &req.Status,
            &req.CreatedAt,
            &userFirstName,
            &userLastName,
            &userAvatar,
        )
        if err != nil {
            return nil, err
        }
        
        req.User = models.User{
            ID:        req.UserID,
            FirstName: userFirstName,
            LastName:  userLastName,
            Avatar:    userAvatar,
        }
        
        requests = append(requests, req)
    }

    return requests, nil
}

func RespondToJoinRequest(requestID int, groupID int, approverID int, approve bool) error {
    // Verify the approver is the group creator
    isCreator, err := IsGroupCreator(groupID, approverID)
    if err != nil {
        return err
    }
    if !isCreator {
        return errors.New("only group creator can respond to join requests")
    }
    
    // Get the request
    var req models.GroupJoinRequest
    err = db.DB.QueryRow(`
        SELECT id, group_id, user_id, status 
        FROM group_join_requests 
        WHERE id = ? AND group_id = ?`,
        requestID, groupID).Scan(&req.ID, &req.GroupID, &req.UserID, &req.Status)
    
    if err != nil {
        return err
    }
    
    // Check if the request is still pending
    if req.Status != "pending" {
        return errors.New("request has already been responded to")
    }
    
    tx, err := db.DB.Begin()
    if err != nil {
        return err
    }
    
    // Update request status
    newStatus := "rejected"
    if approve {
        newStatus = "approved"
        
        // Add user to group members
        _, err = tx.Exec(`
            INSERT INTO group_members (group_id, user_id, status) 
            VALUES (?, ?, 'accepted')`,
            groupID, req.UserID)
        if err != nil {
            tx.Rollback()
            return err
        }
    }
    
    _, err = tx.Exec(`
        UPDATE group_join_requests 
        SET status = ? 
        WHERE id = ?`,
        newStatus, requestID)
    if err != nil {
        tx.Rollback()
        return err
    }
    
    // Create notification for requester
    var groupName string
    err = db.DB.QueryRow(`
        SELECT name 
        FROM groups 
        WHERE id = ?`,
        groupID).Scan(&groupName)
    
    if err != nil {
        tx.Rollback()
        return err
    }
    
    action := "rejected"
    if approve {
        action = "approved"
    }
    
    if err := CreateNotification(models.Notification{
        UserID:     req.UserID,
        FromUserID: &approverID,
        GroupID:    &groupID,
        Type:       "group_join_response",
        Content:    action + " your request to join " + groupName,
    }); err != nil {
        log.Printf("Failed to create join response notification: %v", err)
    }
    
    return tx.Commit()
}

func GetPublicGroups(userID int) ([]models.PublicGroup, error) {
    query := `
        SELECT g.id, g.name, g.description, g.creator_id, g.created_at,
               EXISTS(SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = ? AND gm.status = 'accepted') as is_member,
               COUNT(DISTINCT gm.user_id) as member_count
        FROM groups g
        LEFT JOIN group_members gm ON g.id = gm.group_id AND gm.status = 'accepted'
        WHERE g.is_public = 1
        GROUP BY g.id
        ORDER BY g.created_at DESC
    `
    rows, err := db.DB.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var groups []models.PublicGroup
    for rows.Next() {
        var pg models.PublicGroup
        
        err := rows.Scan(
            &pg.ID,
            &pg.Name,
            &pg.Description,
            &pg.CreatorID,
            &pg.CreatedAt,
            &pg.IsMember,
            &pg.MemberCount,
        )
        if err != nil {
            return nil, err
        }
        
        groups = append(groups, pg)
    }

    return groups, nil
}

func IsGroupCreator(groupID, userID int) (bool, error) {
    query := `
        SELECT COUNT(*) 
        FROM groups 
        WHERE id = ? AND creator_id = ?`
    
    var count int
    err := db.DB.QueryRow(query, groupID, userID).Scan(&count)
    if err != nil {
        return false, err
    }
    
    return count > 0, nil
}
func GetGroupCreator(groupID int) (*models.User, error) {
    var user models.User
    err := db.DB.QueryRow(`
        SELECT u.id, u.first_name, u.last_name, u.avatar, u.email
        FROM users u
        JOIN groups g ON g.creator_id = u.id
        WHERE g.id = ?
    `, groupID).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Avatar, &user.Email)

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, errors.New("group or creator not found")
        }
        return nil, err
    }

    return &user, nil
}
// BrowsePublicGroups returns public groups with join status
func BrowsePublicGroups(userID int) ([]models.PublicGroup, error) {
	query := `
		SELECT 
			g.id, 
			g.name, 
			g.description, 
			g.creator_id, 
			g.created_at,
			g.is_public,
			EXISTS(SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = ? AND gm.status = 'accepted') as is_member,
			(SELECT COUNT(*) FROM group_members WHERE group_id = g.id AND status = 'accepted') as member_count,
			EXISTS(SELECT 1 FROM group_join_requests gjr WHERE gjr.group_id = g.id AND gjr.user_id = ? AND gjr.status = 'pending') as has_requested
		FROM groups g
		WHERE 
			-- Show all public groups
			g.is_public = 1 
			OR 
			-- Show private groups where user is not already a member and hasn't requested to join
			(g.is_public = 0 AND 
			 NOT EXISTS(SELECT 1 FROM group_members gm WHERE gm.group_id = g.id AND gm.user_id = ? AND gm.status = 'accepted') AND
			 NOT EXISTS(SELECT 1 FROM group_join_requests gjr WHERE gjr.group_id = g.id AND gjr.user_id = ? AND gjr.status = 'pending'))
		GROUP BY g.id
		ORDER BY g.created_at DESC
	`
	
	rows, err := db.DB.Query(query, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.PublicGroup
	for rows.Next() {
		var pg models.PublicGroup
		err := rows.Scan(
			&pg.ID,
			&pg.Name,
			&pg.Description,
			&pg.CreatorID,
			&pg.CreatedAt,
			&pg.IsPublic,
			&pg.IsMember,
			&pg.MemberCount,
			&pg.HasRequested,
		)
		if err != nil {
			return nil, err
		}
		
		groups = append(groups, pg)
	}

	return groups, nil
}

// JoinPublicGroup directly adds user to public group
func JoinPublicGroup(groupID, userID int) error {
    // Check if group is public
    var isPublic bool
    err := db.DB.QueryRow(`
        SELECT is_public 
        FROM groups 
        WHERE id = ?`,
        groupID).Scan(&isPublic)
    
    if err != nil {
        return err
    }
    
    if !isPublic {
        return errors.New("group is not public")
    }
    
    // Check if user is already a member
    var count int
    err = db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM group_members 
        WHERE group_id = ? AND user_id = ? AND status = 'accepted'`,
        groupID, userID).Scan(&count)
    
    if err != nil {
        return err
    }
    
    if count > 0 {
        return errors.New("user is already a member of this group")
    }
    
    // Check if there's a pending request
    var pendingCount int
    err = db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM group_members 
        WHERE group_id = ? AND user_id = ? AND status = 'pending'`,
        groupID, userID).Scan(&pendingCount)
    
    if err != nil {
        return err
    }
    
    // If there's a pending request, update it to accepted
    if pendingCount > 0 {
        _, err = db.DB.Exec(`
            UPDATE group_members 
            SET status = 'accepted' 
            WHERE group_id = ? AND user_id = ?`,
            groupID, userID)
        return err
    }
    
    // Otherwise, add user directly
    _, err = db.DB.Exec(`
        INSERT INTO group_members (group_id, user_id, status) 
        VALUES (?, ?, 'accepted')`,
        groupID, userID)
    
    return err
}
// LeaveGroup allows a user to leave a group
func LeaveGroup(groupID, userID int) error {
    // Check if user is a member of the group
    isMember, err := IsGroupMember(groupID, userID)
    if err != nil {
        return err
    }
    if !isMember {
        return errors.New("user is not a member of this group")
    }

    // Check if user is the group creator
    isCreator, err := IsGroupCreator(groupID, userID)
    if err != nil {
        return err
    }
    if isCreator {
        return errors.New("group creator cannot leave the group - transfer ownership first")
    }

    // Remove user from group
    query := `DELETE FROM group_members WHERE group_id = ? AND user_id = ?`
    _, err = db.DB.Exec(query, groupID, userID)
    if err != nil {
        return fmt.Errorf("failed to remove user from group: %v", err)
    }

    return nil
}