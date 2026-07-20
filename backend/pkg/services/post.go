package services

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
)

func CreatePost(post *models.Post, recipientIDs []int) error {
    fmt.Printf("DEBUG: Creating post - UserID: %d, Privacy: %s, IsCloseFriends: %t, Recipients: %v\n", 
        post.UserID, post.Privacy, post.IsCloseFriends, recipientIDs)
    
    tx, err := db.DB.Begin()
    if err != nil {
        return err
    }

    res, err := tx.Exec(`
        INSERT INTO posts (user_id, content, image, privacy, group_id, is_close_friends, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
        post.UserID, 
        post.Content, 
        post.Image,
        post.Privacy,
        post.GroupID,
        post.IsCloseFriends,
        time.Now())
    
    if err != nil {
        fmt.Printf("DEBUG: Insert error: %v\n", err)
        tx.Rollback()
        return err
    }

    postID, err := res.LastInsertId()
    if err != nil {
        tx.Rollback()
        return err
    }

    fmt.Printf("DEBUG: Created post with ID: %d\n", postID)

    if post.Privacy == "private" {
        for _, recipientID := range recipientIDs {
            _, err = tx.Exec(`
                INSERT INTO post_recipients (post_id, user_id)
                VALUES (?, ?)`, postID, recipientID)
            if err != nil {
                tx.Rollback()
                return err
            }
        }
    }

    return tx.Commit()
}

// In your post_service.go
func GetPostsForUser(userID int) ([]models.PostWithUser, error) {
    fmt.Printf("DEBUG: Getting posts for user ID: %d\n", userID)
    
    query := `
        SELECT 
            p.id, p.user_id, p.group_id, p.content, p.image, p.privacy, p.is_close_friends, p.created_at,
            u.id, u.first_name, u.last_name, u.avatar, u.nickname
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE
            (
                p.group_id IS NULL
                AND (
                    p.privacy = 'public'
                    OR (p.privacy = 'private' AND p.user_id = ?)
                    OR (p.privacy = 'almost_private' AND p.is_close_friends = 0 AND (
                        p.user_id = ? OR EXISTS (
                            SELECT 1 FROM followers f 
                            WHERE f.user_id = p.user_id
                              AND f.follower_id = ?
                              AND f.status = 'accepted'
                        )
                    ))
                    OR (p.is_close_friends = 1 AND (
                        p.user_id = ? OR EXISTS (
                            SELECT 1 FROM close_friends cf
                            WHERE cf.user_id = p.user_id
                              AND cf.close_friend_id = ?
                        )
                    ))
                )
            )
            OR (
                p.group_id IS NOT NULL
                AND EXISTS (
                    SELECT 1 FROM group_members gm
                    WHERE gm.group_id = p.group_id
                      AND gm.user_id = ?
                      AND gm.status = 'accepted'
                )
            )
        ORDER BY p.created_at DESC
    `

    fmt.Printf("DEBUG: Executing query: %s\n", query)
    fmt.Printf("DEBUG: With parameters: %d, %d, %d, %d, %d, %d\n", 
        userID, userID, userID, userID, userID, userID)
    
    rows, err := db.DB.Query(query, userID, userID, userID, userID, userID, userID)
    if err != nil {
        fmt.Printf("DEBUG: Query error: %v\n", err)
        return nil, err
    }
    defer rows.Close()

    var posts []models.PostWithUser
    for rows.Next() {
        var post models.PostWithUser
        var groupID sql.NullInt64

        err := rows.Scan(
            &post.ID,
            &post.UserID,
            &groupID,
            &post.Content,
            &post.Image,
            &post.Privacy,
            &post.IsCloseFriends,
            &post.CreatedAt,
            &post.User.ID,
            &post.User.FirstName,
            &post.User.LastName,
            &post.User.Avatar,
            &post.User.Nickname,
        )
        if err != nil {
            fmt.Printf("DEBUG: Row scan error: %v\n", err)
            return nil, err
        }

        if groupID.Valid {
            gid := int(groupID.Int64)
            post.GroupID = &gid
        } else {
            post.GroupID = nil
        }

        posts = append(posts, post)
    }

    fmt.Printf("DEBUG: Found %d posts for user %d\n", len(posts), userID)
    for i, post := range posts {
        fmt.Printf("DEBUG: Post %d - ID: %d, UserID: %d, Privacy: %s, IsCloseFriends: %t\n", 
            i, post.ID, post.UserID, post.Privacy, post.IsCloseFriends)
    }

    return posts, nil
}


func AddCommentWithImage(postID, userID int, content, image string) (int, error) {
    res, err := db.DB.Exec(`
        INSERT INTO comments (post_id, user_id, content, image, created_at)
        VALUES (?, ?, ?, ?, ?)`,
        postID, userID, content, image, time.Now())
    if err != nil {
        return 0, err
    }
    
    id, err := res.LastInsertId()
    if err != nil {
        return 0, err
    }

    // Get post author to notify them
    var authorID int
    err = db.DB.QueryRow("SELECT user_id FROM posts WHERE id = ?", postID).Scan(&authorID)
    if err == nil && authorID != userID {
        // Create notification for post owner
        postIDInt := int(postID)
        if err := CreateNotification(models.Notification{
            UserID:     authorID,
            FromUserID: &userID,
            PostID:     &postIDInt,
            Type:       "comment",
            Content:    "commented on your post",
        }); err != nil {
            log.Printf("Failed to create comment notification: %v", err)
        }
    }

    return int(id), nil
}

// Update GetCommentsForPost to handle NULL images
func GetCommentsForPost(postID int) ([]models.CommentWithUser, error) {
    rows, err := db.DB.Query(`
        SELECT 
            c.id, c.post_id, c.user_id, c.content, c.image, c.created_at,
            u.first_name, u.last_name, u.avatar
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.post_id = ?
        ORDER BY c.created_at ASC`, postID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []models.CommentWithUser
    for rows.Next() {
        var comment models.CommentWithUser
        var image sql.NullString // Use NullString to handle NULL values
        
        err := rows.Scan(
            &comment.ID,
            &comment.PostID,
            &comment.UserID,
            &comment.Content,
            &image, // Scan into NullString
            &comment.CreatedAt,
            &comment.User.FirstName,
            &comment.User.LastName,
            &comment.User.Avatar,
        )
        if err != nil {
            return nil, err
        }
        
        // Convert NullString to regular string (empty string if NULL)
        if image.Valid {
            comment.Image = image.String
        } else {
            comment.Image = ""
        }
        
        comments = append(comments, comment)
    }

    return comments, nil
}

// Update GetCommentWithUser to handle NULL images
func GetCommentWithUser(commentID int) (*models.CommentWithUser, error) {
    var comment models.CommentWithUser
    var image sql.NullString // Use NullString to handle NULL values
    
    err := db.DB.QueryRow(`
        SELECT 
            c.id, c.post_id, c.user_id, c.content, c.image, c.created_at,
            u.first_name, u.last_name, u.avatar
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.id = ?`, commentID).Scan(
        &comment.ID,
        &comment.PostID,
        &comment.UserID,
        &comment.Content,
        &image, // Scan into NullString
        &comment.CreatedAt,
        &comment.User.FirstName,
        &comment.User.LastName,
        &comment.User.Avatar,
    )
    if err != nil {
        return nil, err
    }
    
    // Convert NullString to regular string
    if image.Valid {
        comment.Image = image.String
    } else {
        comment.Image = ""
    }
    
    return &comment, nil
}

func IsUserInGroup(userID, groupID int) (bool, error) {
	var exists bool
	err := db.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM group_members
			WHERE user_id = ? AND group_id = ?
		)
	`, userID, groupID).Scan(&exists)
	return exists, err
}

// Create a group post
func CreateGroupPost(post *models.GroupPost) (int64, error) {
	res, err := db.DB.Exec(`
		INSERT INTO group_posts (group_id, user_id, content, created_at)
		VALUES (?, ?, ?, ?)
	`, post.GroupID, post.UserID, post.Content, post.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
func GetCloseFriendsPosts(userID int) ([]models.PostWithUser, error) {
    rows, err := db.DB.Query(`
        SELECT 
            p.id, p.user_id, p.content, p.image, p.privacy, p.is_close_friends, p.created_at,
            u.id, u.first_name, u.last_name, u.avatar, u.nickname
        FROM posts p
        JOIN users u ON p.user_id = u.id
        JOIN close_friends cf ON p.user_id = cf.close_friend_id
        WHERE cf.user_id = ? 
        AND p.is_close_friends = 1
        AND (p.privacy = 'public' OR p.privacy = 'almost_private')
        ORDER BY p.created_at DESC
    `, userID)
    
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var posts []models.PostWithUser
    for rows.Next() {
        var post models.PostWithUser
        err := rows.Scan(
            &post.ID,
            &post.UserID,
            &post.Content,
            &post.Image,
            &post.Privacy,
            &post.IsCloseFriends,
            &post.CreatedAt,
            &post.User.ID,
            &post.User.FirstName,
            &post.User.LastName,
            &post.User.Avatar,
            &post.User.Nickname,
        )
        if err != nil {
            return nil, err
        }
        posts = append(posts, post)
    }

    return posts, nil
}