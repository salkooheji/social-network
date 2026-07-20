package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
)

func CreateNotification(notif models.Notification) error {
    if notif.Type == "follow_request" && notif.FromUserID != nil {
        // Check if a notification already exists for this pair
        var existingID int
        err := db.DB.QueryRow(`
            SELECT id FROM notifications 
            WHERE user_id=? AND from_user_id=? AND type='follow_request'
        `, notif.UserID, *notif.FromUserID).Scan(&existingID)
        
        if err == nil {
            // Notification exists, update it to mark as unread and update content/timestamp
            _, err = db.DB.Exec(`
                UPDATE notifications SET is_read = 0, content = ?, created_at = ?
                WHERE id = ?`,
                notif.Content, time.Now().UTC(), existingID)
            return err
        } else if err != sql.ErrNoRows {
            return err
        }
        
        // No existing notification, create a new one
        _, err = db.DB.Exec(`
            INSERT INTO notifications (user_id, from_user_id, type, content, is_read, created_at)
            VALUES (?, ?, 'follow_request', ?, 0, ?)`,
            notif.UserID, *notif.FromUserID, notif.Content, time.Now().UTC())
        return err
    }

    // default path for other types (unchanged)
    _, err := db.DB.Exec(`
        INSERT INTO notifications (user_id, from_user_id, group_id, post_id, request_id, type, content, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
        notif.UserID, notif.FromUserID, notif.GroupID, notif.PostID, notif.RequestID,
        notif.Type, notif.Content, time.Now().UTC())
    return err
}

func GetNotificationsByUser(userID int) ([]models.Notification, error) {
	rows, err := db.DB.Query(`
        SELECT 
        n.id, 
        n.user_id, 
        n.from_user_id, 
        n.group_id, 
        n.request_id,  -- Add this
        n.type, 
        n.content, 
        n.is_read, 
        n.created_at,
        COALESCE(u.first_name, '') as first_name,
        COALESCE(u.last_name, '') as last_name,
        COALESCE(u.avatar, '') as avatar
    FROM notifications n
    LEFT JOIN users u ON n.from_user_id = u.id
    WHERE n.user_id = ?
    ORDER BY n.created_at DESC
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var notif models.Notification
		var fromUserID, groupID, requestID sql.NullInt64 // Add requestID

		err := rows.Scan(
			&notif.ID,
			&notif.UserID,
			&fromUserID,
			&groupID,
			&requestID,
			&notif.Type,
			&notif.Content,
			&notif.IsRead,
			&notif.CreatedAt,
			&notif.Sender.FirstName,
			&notif.Sender.LastName,
			&notif.Sender.Avatar,
		)
		if err != nil {
			log.Printf("Error scanning notification: %v", err)
			continue
		}

		if requestID.Valid {
			val := int(requestID.Int64)
			notif.RequestID = &val
		}

		if fromUserID.Valid {
			val := int(fromUserID.Int64)
			notif.FromUserID = &val
			notif.Sender.ID = val
		}

		if groupID.Valid {
			val := int(groupID.Int64)
			notif.GroupID = &val
		}

		notifications = append(notifications, notif)
	}

	return notifications, nil
}

func MarkNotificationAsRead(notificationID int) error {
	_, err := db.DB.Exec(`
		UPDATE notifications 
		SET is_read = 1
		WHERE id = ?`, notificationID)
	return err
}

func DeleteNotification(notificationID int) error {
	_, err := db.DB.Exec(`
		DELETE FROM notifications 
		WHERE id = ?`, notificationID)
	return err
}

// // Additional specialized functions
// func CreateFollowRequestNotification(userID, fromUserID int) error {
// 	content := "sent you a follow request"
// 	return CreateNotification(models.Notification{
// 		UserID:     userID,
// 		FromUserID: &fromUserID,
// 		Type:       "follow_request",
// 		Content:    content,
// 	})
// }

func CreateGroupInviteNotification(userID, fromUserID, groupID int) error {
	content := "invited you to join a group"
	return CreateNotification(models.Notification{
		UserID:     userID,
		FromUserID: &fromUserID,
		GroupID:    &groupID,
		Type:       "group_invite",
		Content:    content,
	})
}

// services/user.go or similar service file
func UpdateFollowStatus(followerID, userID int, action string) error {
    status := "accepted"
    if action != "accept" {
        status = "declined"
    }

    _, err := db.DB.Exec(`
        UPDATE followers SET status = ? 
        WHERE user_id = ? AND follower_id = ?`,
        status, userID, followerID)
    if err != nil {
        return err
    }

    // Create notification for follower about the response
    actionStr := "accepted"
    if action != "accept" {
        actionStr = "declined"
    }

    if err := CreateNotification(models.Notification{
        UserID:     followerID,
        FromUserID: &userID,
        Type:       "follow_response",
        Content:    actionStr + " your follow request",
    }); err != nil {
        log.Printf("Failed to create follow response notification: %v", err)
    }

    return nil
}

// services/notification.go
func DeleteOpenFollowRequestsForPair(userID, fromUserID int) error {
	_, err := db.DB.Exec(`
        DELETE FROM notifications
        WHERE user_id = ? AND from_user_id = ? AND type = 'follow_request' AND is_read = 0
    `, userID, fromUserID)
	return err
}

func GetNotificationByID(id int) (*models.Notification, error) {
	var notification models.Notification

	// Use sql.Null types for nullable fields
	var (
		fromUserID sql.NullInt64
		groupID    sql.NullInt64
		postID     sql.NullInt64
	)

	err := db.DB.QueryRow(`
        SELECT 
            id, 
            user_id, 
            from_user_id, 
            group_id, 
            type, 
            content, 
            is_read, 
            created_at,
            post_id
        FROM notifications 
        WHERE id = ?`,
		id,
	).Scan(
		&notification.ID,
		&notification.UserID,
		&fromUserID,
		&groupID,
		&notification.Type,
		&notification.Content,
		&notification.IsRead,
		&notification.CreatedAt,
		&postID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get notification: %w", err)
	}

	// Convert nullable fields to pointers
	if fromUserID.Valid {
		val := int(fromUserID.Int64)
		notification.FromUserID = &val
	}

	if groupID.Valid {
		val := int(groupID.Int64)
		notification.GroupID = &val
	}

	if postID.Valid {
		val := int(postID.Int64)
		notification.PostID = &val
	}

	return &notification, nil
}
