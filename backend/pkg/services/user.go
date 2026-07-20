package services

import (
	"database/sql"
	"fmt"
	"log"

	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
)

func FollowUser(followerID, userID int) error {
    // 1) public or private?
    var isPublic bool
    if err := db.DB.QueryRow("SELECT is_public FROM users WHERE id = ?", userID).Scan(&isPublic); err != nil {
        return err
    }
    targetStatus := "pending"
    if isPublic {
        targetStatus = "accepted"
    }

    // 2) Check if a follow relationship already exists with any status
    var currentStatus string
    err := db.DB.QueryRow(`
        SELECT status FROM followers 
        WHERE user_id = ? AND follower_id = ?`,
        userID, followerID).Scan(&currentStatus)
    
    if err == sql.ErrNoRows {
        // No existing relationship, create a new one
        _, err = db.DB.Exec(`
            INSERT INTO followers (user_id, follower_id, status, created_at)
            VALUES (?, ?, ?, CURRENT_TIMESTAMP)`,
            userID, followerID, targetStatus)
        if err != nil {
            return err
        }
    } else if err != nil {
        return err
    } else {
        // Relationship exists, update it
        _, err = db.DB.Exec(`
            UPDATE followers SET status = ?, created_at = CURRENT_TIMESTAMP
            WHERE user_id = ? AND follower_id = ?`,
            targetStatus, userID, followerID)
        if err != nil {
            return err
        }
    }

    createPendingNotif := func() {
        // create only if there isn't an open pending follow_request already
        _, _ = db.DB.Exec(`
            INSERT INTO notifications (user_id, from_user_id, type, content, is_read, created_at)
            SELECT ?, ?, 'follow_request', 'sent you a follow request', 0, CURRENT_TIMESTAMP
            WHERE NOT EXISTS (
                SELECT 1 FROM notifications
                WHERE user_id = ? AND from_user_id = ? AND type = 'follow_request' AND is_read = 0
            )
        `, userID, followerID, userID, followerID)
    }

    // Create notification if needed
    if !isPublic && targetStatus == "pending" {
        createPendingNotif()
    }
    
    return nil
}

func UnfollowUser(followerID int, targetUserID int) error {
    fmt.Printf("[DEBUG] UnfollowUser called: user_id=%d, follower_id=%d\n", targetUserID, followerID)
    
    // Instead of deleting, update the status to 'declined'
    res, err := db.DB.Exec(`
        UPDATE followers SET status = 'declined'
        WHERE user_id = ? AND follower_id = ?`,
        targetUserID, followerID)
    
    if err != nil {
        fmt.Printf("[DEBUG] SQL error: %v\n", err)
        return err
    }
    
    rows, _ := res.RowsAffected()
    fmt.Printf("[DEBUG] Rows affected: %d\n", rows)
    
    // Also delete any pending follow request notifications
    err = DeleteOpenFollowRequestsForPair(targetUserID, followerID)
    if err != nil {
        fmt.Printf("[DEBUG] Failed to delete notification: %v\n", err)
    }
    
    return nil
}

func GetFollowers(userID int) ([]models.User, error) {
	rows, err := db.DB.Query(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.avatar, u.nickname
		FROM followers f
		JOIN users u ON f.follower_id = u.id
		WHERE f.user_id = ? AND f.status = 'accepted'`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followers []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Avatar, &user.Nickname)
		if err != nil {
			return nil, err
		}
		followers = append(followers, user)
	}

	return followers, nil
}

func GetFollowing(userID int) ([]models.User, error) {
	rows, err := db.DB.Query(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.avatar, u.nickname
		FROM followers f
		JOIN users u ON f.user_id = u.id
		WHERE f.follower_id = ? AND f.status = 'accepted'`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var following []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Avatar, &user.Nickname)
		if err != nil {
			return nil, err
		}
		following = append(following, user)
	}

	return following, nil
}

func GetPendingFollowRequests(userID int) ([]models.User, error) {
	rows, err := db.DB.Query(`
		SELECT u.id, u.email, u.first_name, u.last_name, u.avatar, u.nickname
		FROM followers f
		JOIN users u ON f.follower_id = u.id
		WHERE f.user_id = ? AND f.status = 'pending'`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Avatar, &user.Nickname)
		if err != nil {
			return nil, err
		}
		requests = append(requests, user)
	}

	return requests, nil
}

func RespondToFollowRequest(userID, followerID int, accept bool) error {
	status := "accepted"
	if !accept {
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
	action := "accepted"
	if !accept {
		action = "declined"
	}

	if err := CreateNotification(models.Notification{
		UserID:     followerID,
		FromUserID: &userID,
		Type:       "follow_response",
		Content:    action + " your follow request",
	}); err != nil {
		log.Printf("Failed to create follow response notification: %v", err)
	}

	return nil
}

func GetPostsByUser(userID int) ([]models.PostWithUser, error) {
	rows, err := db.DB.Query(`
        SELECT 
            p.id, p.user_id, p.content, p.image, p.privacy, p.created_at,
            u.id as "user_id", u.first_name, u.last_name, u.avatar, u.nickname
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.user_id = ?
        ORDER BY p.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.PostWithUser
	for rows.Next() {
		var post models.PostWithUser
		err := rows.Scan(
			&post.ID, &post.UserID, &post.Content, &post.Image, &post.Privacy, &post.CreatedAt,
			&post.User.ID, &post.User.FirstName, &post.User.LastName, &post.User.Avatar, &post.User.Nickname,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func CheckFollowStatus(currentUserID, targetUserID int) (string, error) {
	// Handle self-check scenario
	if currentUserID == targetUserID {
		return "self", nil
	}

	var status string
	query := `
		SELECT status 
		FROM followers 
		WHERE user_id = ? AND follower_id = ?
	`

	err := db.DB.QueryRow(query, targetUserID, currentUserID).Scan(&status)

	switch {
	case err == sql.ErrNoRows:
		return "not_following", nil
	case err != nil:
		return "", err
	}

	return status, nil
}

func UpdateUserProfile(user *models.User) error {
	// Validate input (same as registration)
	if len(user.FirstName) > 50 {
		return fmt.Errorf("first name must be 50 characters or less")
	}
	if len(user.LastName) > 50 {
		return fmt.Errorf("last name must be 50 characters or less")
	}
	if len(user.Nickname) > 20 {
		return fmt.Errorf("nickname must be 20 characters or less")
	}
	if len(user.AboutMe) > 100 {
		return fmt.Errorf("about me must be 100 characters or less")
	}
	// Fetch current avatar to preserve if not provided
	var currentAvatar string
	err := db.DB.QueryRow(`SELECT avatar FROM users WHERE id = ?`, user.ID).Scan(&currentAvatar)
	if err != nil {
		return fmt.Errorf("failed to fetch current user: %v", err)
	}

	// Only update avatar if provided
	if user.Avatar == "" {
		user.Avatar = currentAvatar
	}

	// Now user.IsPublic is already set by controller if frontend sent it
	// No need for weird boolean logic

	_, err = db.DB.Exec(`
        UPDATE users 
        SET first_name = ?, last_name = ?, dob = ?, avatar = ?, nickname = ?, about_me = ?, is_public = ?
        WHERE id = ?`,
		user.FirstName, user.LastName, user.Dob, user.Avatar, user.Nickname, user.AboutMe, user.IsPublic, user.ID)

	return err
}

func GetUserBasicInfo(userID int) (*models.User, error) {
	row := db.DB.QueryRow(`SELECT id, first_name, last_name FROM users WHERE id = ?`, userID)

	var user models.User
	err := row.Scan(&user.ID, &user.FirstName, &user.LastName)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
// GetCloseFriends retrieves a user's close friends list
func GetCloseFriends(userID int) ([]int, error) {
    var closeFriends []int
    
    rows, err := db.DB.Query(`
        SELECT close_friend_id 
        FROM close_friends 
        WHERE user_id = ? 
        ORDER BY created_at DESC
    `, userID)
    
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var friendID int
        if err := rows.Scan(&friendID); err != nil {
            return nil, err
        }
        closeFriends = append(closeFriends, friendID)
    }

    return closeFriends, nil
}

// UpdateCloseFriends updates a user's close friends list
func UpdateCloseFriends(userID int, closeFriends []int) error {
    // Start transaction
    tx, err := db.DB.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Delete existing close friends
    _, err = tx.Exec("DELETE FROM close_friends WHERE user_id = ?", userID)
    if err != nil {
        return err
    }

    // Insert new close friends
    for _, friendID := range closeFriends {
        // Check if the friend is actually a follower (optional but recommended)
        var status string
        err := tx.QueryRow(`
            SELECT status FROM followers 
            WHERE user_id = ? AND follower_id = ? AND status = 'accepted'
        `, userID, friendID).Scan(&status)
        
        if err == sql.ErrNoRows {
            // Skip if not a follower
            continue
        } else if err != nil {
            return err
        }

        _, err = tx.Exec(`
            INSERT INTO close_friends (user_id, close_friend_id, created_at)
            VALUES (?, ?, CURRENT_TIMESTAMP)
        `, userID, friendID)
        if err != nil {
            return err
        }
    }

    return tx.Commit()
}

// IsCloseFriend checks if a user is in another user's close friends list
func IsCloseFriend(userID, potentialFriendID int) (bool, error) {
    var exists bool
    err := db.DB.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM close_friends 
            WHERE user_id = ? AND close_friend_id = ?
        )
    `, userID, potentialFriendID).Scan(&exists)
    
    return exists, err
}