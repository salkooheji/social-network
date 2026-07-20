	package models

	import (
		"time"
	)

	type User struct {
		ID        int       `json:"id"`
		Email     string    `json:"email"`
		Password  string    `json:"password"`
		FirstName string    `json:"firstName"`
		LastName  string    `json:"lastName"`
		Dob       time.Time `json:"dob"`
		Avatar    string    `json:"avatar"`
		Nickname  string    `json:"nickname"`
		AboutMe   string    `json:"aboutMe"`
		IsPublic  bool      `json:"isPublic"`
		CreatedAt time.Time `json:"createdAt"`
		Followers     int       `json:"followers"`
		Following     int       `json:"following"`
		PostsCount    int       `json:"postsCount"`
		FollowStatus string `json:"followStatus,omitempty"` // For follow requests
	}

	type Follower struct {
		ID         int       `json:"id"`
		UserID     int       `json:"userId"`
		FollowerID int       `json:"followerId"`
		Status     string    `json:"status"`
		CreatedAt  time.Time `json:"createdAt"`
	}

	type Post struct {
		ID             int       `json:"id"`
		UserID         int       `json:"user_id"`
		Content        string    `json:"content"`
		Image          string    `json:"image"`
		Privacy        string    `json:"privacy"`
		GroupID        *int      `json:"group_id,omitempty"`
		IsCloseFriends bool      `json:"is_close_friends"`
		CreatedAt      time.Time `json:"created_at"`
	}

	type Comment struct {
		ID        int       `json:"id"`
		PostID    int       `json:"postId"`
		UserID    int       `json:"userId"`
		Content   string    `json:"content"`
		CreatedAt time.Time `json:"createdAt"`
	}

	type Group struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		CreatorID   int    `json:"creatorId"`
		IsPublic    bool   `json:"isPublic"`
		CreatedAt   string `json:"createdAt"`
	}

	type GroupMember struct {
		ID        int       `json:"id"`
		GroupID   int       `json:"groupId"`
		UserID    int       `json:"userId"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"createdAt"`
	}

	type Message struct {
		ID         int64      `json:"id"`
		TempID     int64      `json:"tempId,omitempty"`   // Keep this
		SenderID   int        `json:"senderId"`
		ReceiverID *int       `json:"receiverId,omitempty"` // Pointer to handle null
		GroupID    *int       `json:"groupId,omitempty"`    // Pointer to handle null
		Content    string     `json:"content"`
		CreatedAt  time.Time  `json:"createdAt"`
		Sender     User       `json:"sender,omitempty"` // Add this for sender info
		IsEvent bool         `json:"isEvent,omitempty"`
		Event   *Event       `json:"event,omitempty"`
	}

	type Notification struct {
		ID         int       `json:"id"`
		UserID     int       `json:"user_id"`
		FromUserID *int      `json:"from_user_id"`
		GroupID    *int      `json:"group_id"`
		PostID     *int      `json:"post_id"` 
		RequestID  *int      `json:"request_id"` // Add this field
		Type       string    `json:"type"`
		Content    string    `json:"content"`
		IsRead     bool      `json:"is_read"`
		CreatedAt  time.Time `json:"created_at"`
		Sender     User      `json:"sender"`
	}

	type GroupPost struct {
		ID        int     `json:"id"`
		GroupID   int     `json:"groupId"`
		UserID    int     `json:"userId"`
		Content   string    `json:"content"`
		CreatedAt time.Time `json:"createdAt"`
	}

	type PostWithUser struct {
		Post
		User User `json:"user"`
	}

	type CommentWithUser struct {
		ID        int       `json:"id"`
		PostID    int       `json:"post_id"`
		UserID    int       `json:"user_id"`
		Content   string    `json:"content"`
		Image     string    `json:"image,omitempty"` // Make sure this exists
		CreatedAt time.Time `json:"created_at"`
		User      struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Avatar    string `json:"avatar"`
		} `json:"user"`
	}
	type Conversation struct {
		ID          int       `json:"id"`
		Name        string    `json:"name"`
		Avatar      string    `json:"avatar"`
		LastMessage string    `json:"lastMessage"`
		LastTime    time.Time `json:"lastTime"`
		Unread      int       `json:"unread"`
		IsGroup     bool      `json:"isGroup"`
	}
	type Event struct {
		ID          int       `json:"id"`
		GroupID     int       `json:"groupId"`
		CreatorID   int       `json:"creatorId"`
		Title       string    `json:"title"`
		Description string    `json:"description"`
		EventTime   time.Time `json:"eventTime"`
		CreatedAt   time.Time `json:"createdAt"`
	}

	type EventResponse struct {
		ID        int       `json:"id"`
		EventID   int       `json:"eventId"`
		UserID    int       `json:"userId"`
		Response  string    `json:"response"`
		CreatedAt time.Time `json:"createdAt"`
	
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Avatar    string `json:"avatar"`
	}
	
	type EventWithResponses struct {
		Event
		Creator    User            `json:"creator"`
		Responses  []EventResponse `json:"responses"`
		UserStatus string          `json:"userStatus,omitempty"`
	}
	type GroupInvitation struct {
		ID        int       `json:"id"`
		GroupID   int       `json:"groupId"`
		InviterID int       `json:"inviterId"`
		InviteeID int       `json:"inviteeId"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"createdAt"`
		Group     Group     `json:"group,omitempty"`
		Inviter   User      `json:"inviter,omitempty"`
	}
	
	type GroupJoinRequest struct {
		ID        int       `json:"id"`
		GroupID   int       `json:"groupId"`
		UserID    int       `json:"userId"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"createdAt"`
		Group     Group     `json:"group,omitempty"`
		User      User      `json:"user,omitempty"`
	}
	type PublicGroup struct {
		Group
		IsMember     bool `json:"isMember"`
		MemberCount  int  `json:"memberCount"`
		HasRequested bool `json:"hasRequested"` // New field to track if user has requested to join
		IsPublic     bool `json:"isPublic"`     // Explicit field for clarity
	}	