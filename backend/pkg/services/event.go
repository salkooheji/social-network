package services

import (
	"socialNetwork/pkg/db"
	"socialNetwork/pkg/models"
	"time"
)

// CreateEvent inserts a new group event.
func CreateEvent(event *models.Event) (int64, error) {
	res, err := db.DB.Exec(`
		INSERT INTO events (group_id, creator_id, title, description, event_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		event.GroupID, event.CreatorID, event.Title, event.Description, event.EventTime, event.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// RespondToEvent adds or updates a user's response to an event.
func RespondToEvent(eventID, userID int, response string) error {
	_, err := db.DB.Exec(`
		INSERT INTO event_responses (event_id, user_id, response, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(event_id, user_id) DO UPDATE SET response = excluded.response`,
		eventID, userID, response, time.Now())
	return err
}

// GetEventWithResponses returns event info with creator and response details.
func GetEventWithResponses(eventID, currentUserID int) (*models.EventWithResponses, error) {
    row := db.DB.QueryRow(`
        SELECT e.id, e.group_id, e.creator_id, e.title, e.description, e.event_time, e.created_at,
               u.id, u.first_name, u.last_name, u.avatar
        FROM events e
        JOIN users u ON u.id = e.creator_id
        WHERE e.id = ?`, eventID)

    var ev models.EventWithResponses
    if err := row.Scan(
        &ev.ID, &ev.GroupID, &ev.CreatorID, &ev.Title, &ev.Description, &ev.EventTime, &ev.CreatedAt,
        &ev.Creator.ID, &ev.Creator.FirstName, &ev.Creator.LastName, &ev.Creator.Avatar,
    ); err != nil {
        return nil, err
    }

    // Now load responses with user names
    rows, err := db.DB.Query(`
        SELECT r.id, r.event_id, r.user_id, r.response, r.created_at,
               u.first_name, u.last_name, u.avatar
        FROM event_responses r
        JOIN users u ON u.id = r.user_id
        WHERE r.event_id = ?`, eventID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var r models.EventResponse
        if err := rows.Scan(
            &r.ID, &r.EventID, &r.UserID, &r.Response, &r.CreatedAt,
            &r.FirstName, &r.LastName, &r.Avatar,
        ); err != nil {
            return nil, err
        }
        if r.UserID == currentUserID {
            ev.UserStatus = r.Response
        }
        ev.Responses = append(ev.Responses, r)
    }
    return &ev, nil
}


func GetGroupEvents(groupID int) ([]models.Event, error) {
	rows, err := db.DB.Query(`
		SELECT id, group_id, creator_id, title, description, event_time, created_at
		FROM events
		WHERE group_id = ?
		ORDER BY event_time ASC`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		if err := rows.Scan(&e.ID, &e.GroupID, &e.CreatorID, &e.Title, &e.Description, &e.EventTime, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

func GetEventByID(eventID int) (*models.Event, error) {
	row := db.DB.QueryRow(`
		SELECT id, group_id, creator_id, title, description, event_time, created_at
		FROM events WHERE id = ?`, eventID)

	var e models.Event
	err := row.Scan(&e.ID, &e.GroupID, &e.CreatorID, &e.Title, &e.Description, &e.EventTime, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}
