package services

import (
	"database/sql"
	"errors"
	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
	 
)

func GetPrivateMessages(userID1, userID2 int) ([]models.Message, error) {
	rows, err := db.DB.Query(`
		SELECT id, sender_id, receiver_id, group_id, content, created_at
		FROM messages
		WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
		ORDER BY created_at ASC`,
		userID1, userID2, userID2, userID1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanMessages(rows)
}

func GetGroupMessages(groupID int) ([]models.Message, error) {
    query := `
        SELECT 
            m.id, 
            m.sender_id, 
            m.group_id, 
            m.content, 
            m.created_at,
            u.first_name,
            u.last_name,
            u.avatar
        FROM messages m
        JOIN users u ON m.sender_id = u.id
        WHERE m.group_id = ?
        ORDER BY m.created_at ASC
    `
    rows, err := db.DB.Query(query, groupID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var messages []models.Message
    for rows.Next() {
        var msg models.Message
        err := rows.Scan(
            &msg.ID,
            &msg.SenderID,
            &msg.GroupID,
            &msg.Content,
            &msg.CreatedAt,
            &msg.Sender.FirstName,
            &msg.Sender.LastName,
            &msg.Sender.Avatar,
        )
        if err != nil {
            return nil, err
        }
        messages = append(messages, msg)
    }

    if err = rows.Err(); err != nil {
        return nil, err
    }

    return messages, nil
}

func SendMessage(message *models.Message) (int64, error) {
	var receiverID, groupID interface{}
	
	if message.ReceiverID != nil {
		receiverID = *message.ReceiverID
	} else {
		receiverID = nil
	}
	
	if message.GroupID != nil {
		groupID = *message.GroupID
	} else {
		groupID = nil
	}

	result, err := db.DB.Exec(`
		INSERT INTO messages 
		(sender_id, receiver_id, group_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		message.SenderID, receiverID, groupID, 
		message.Content, message.CreatedAt)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
} 

func SaveMessage(message *models.Message) (int64, error) {
	var res sql.Result
	var err error

	if message.ReceiverID != nil {
		// Private message
		res, err = db.DB.Exec(`
			INSERT INTO messages (sender_id, receiver_id, content) 
			VALUES (?, ?, ?)`,
			message.SenderID, *message.ReceiverID, message.Content)
	} else if message.GroupID != nil {
		// Group message
		res, err = db.DB.Exec(`
			INSERT INTO messages (sender_id, group_id, content) 
			VALUES (?, ?, ?)`,
			message.SenderID, *message.GroupID, message.Content)
	} else {
		return 0, errors.New("message must have either a receiver or a group")
	}

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func GetMessage(id int64) (*models.Message, error) {
	var msg models.Message
	var receiverID, groupID sql.NullInt64

	err := db.DB.QueryRow(`
		SELECT id, sender_id, receiver_id, group_id, content, created_at 
		FROM messages 
		WHERE id = ?`, id).Scan(
		&msg.ID,
		&msg.SenderID,
		&receiverID,
		&groupID,
		&msg.Content,
		&msg.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if receiverID.Valid {
		rid := int(receiverID.Int64)
		msg.ReceiverID = &rid
	}
	
	if groupID.Valid {
		gid := int(groupID.Int64)
		msg.GroupID = &gid
	}

	return &msg, nil
}

// Helper function for scanning messages
func scanMessages(rows *sql.Rows) ([]models.Message, error) {
	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		var receiverID, groupID sql.NullInt64
		
		err := rows.Scan(
			&msg.ID,
			&msg.SenderID,
			&receiverID,
			&groupID,
			&msg.Content,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		
		if receiverID.Valid {
			recID := int(receiverID.Int64)
			msg.ReceiverID = &recID
		}
		
		if groupID.Valid {
			grpID := int(groupID.Int64)
			msg.GroupID = &grpID
		}
		
		messages = append(messages, msg)
	}
	return messages, nil
}