package db

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"time"
)

type Seeder struct {
	db *sql.DB
}

func NewSeeder(db *sql.DB) *Seeder {
	return &Seeder{db: db}
}

func (s *Seeder) Seed() error {
	log.Println("Seeding database...")
	
	// Clear existing data (excluding users table)
	if err := s.clearTables(); err != nil {
		return err
	}
	
	// Seed users
	users, err := s.seedUsers(20)
	if err != nil {
		return err
	}
	
	// Seed followers
	if err := s.seedFollowers(users); err != nil {
		return err
	}
	
	// Seed posts
	posts, err := s.seedPosts(users, 50)
	if err != nil {
		return err
	}
	
	// Seed comments
	if err := s.seedComments(users, posts, 200); err != nil {
		return err
	}
	
	// Seed groups (all public)
	groups, err := s.seedGroups(users, 5)
	if err != nil {
		return err
	}
	
	// Seed group members
	if err := s.seedGroupMembers(groups, users); err != nil {
		return err
	}
	
	// Seed group invitations
	if err := s.seedGroupInvitations(groups, users); err != nil {
		return err
	}
	
	// Seed group join requests
	if err := s.seedGroupJoinRequests(groups, users); err != nil {
		return err
	}
	
	// Seed group posts
	if err := s.seedGroupPosts(groups, users, 30); err != nil {
		return err
	}
	
	// Seed messages
	if err := s.seedMessages(users, 100); err != nil {
		return err
	}
	
	// Seed notifications
	if err := s.seedNotifications(users, 50); err != nil {
		return err
	}
	
	// Seed events
	if err := s.seedEvents(groups, users, 10); err != nil {
		return err
	}
	
	// Seed event responses
	if err := s.seedEventResponses(groups, users); err != nil {
		return err
	}
	
	log.Println("Database seeded successfully!")
	return nil
}

func (s *Seeder) clearTables() error {
	// Tables to clear (excluding users)
	tables := []string{
		"group_invitations",
		"group_join_requests",
		"notifications",
		"messages",
		"group_posts",
		"group_members",
		"groups",
		"comments",
		"post_recipients",
		"posts",
		"followers",
		"event_responses",
		"events",
	}
	
	for _, table := range tables {
		if _, err := s.db.Exec("DELETE FROM " + table); err != nil {
			return err
		}
		if _, err := s.db.Exec("DELETE FROM sqlite_sequence WHERE name = ?", table); err != nil {
			// Ignore error if sequence doesn't exist
			continue
		}
	}
	return nil
}

func (s *Seeder) seedUsers(count int) ([]int64, error) {
    firstNames := []string{"John", "Jane", "Michael", "Emily", "David", "Sarah", "Robert", "Jennifer", "William", "Lisa"}
    lastNames := []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Miller", "Davis", "Garcia", "Rodriguez", "Wilson"}
    domains := []string{"gmail.com", "yahoo.com", "hotmail.com", "outlook.com", "protonmail.com"}
    
    var userIDs []int64
    usedEmails := make(map[string]bool) // Track used emails
    
    for i := 0; i < count; i++ {
        var email string
        var firstName string
        var lastName string
        
        // Generate unique email
        for {
            firstName = firstNames[rand.Intn(len(firstNames))]
            lastName = lastNames[rand.Intn(len(lastNames))]
            domain := domains[rand.Intn(len(domains))]
            email = fmt.Sprintf("%s.%s%d@%s", 
                firstName, 
                lastName, 
                rand.Intn(1000), // Add random number to ensure uniqueness
                domain,
            )
            
            if !usedEmails[email] {
                usedEmails[email] = true
                break
            }
        }
        
        password := "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi"
        dob := time.Date(
            rand.Intn(30)+1980,  // year
            time.Month(rand.Intn(12)+1),  // month
            rand.Intn(28)+1,  // day
            0, 0, 0, 0,  // hour, min, sec, nsec
            time.UTC,
        )
        avatar := fmt.Sprintf("https://i.pravatar.cc/150?img=%d", i+1)
        aboutMe := "Hi, I'm " + firstName + " " + lastName + "!"
        isPublic := rand.Intn(2) == 1
        
        res, err := s.db.Exec(
            "INSERT INTO users (email, password, first_name, last_name, dob, avatar, nickname, about_me, is_public) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
            email, password, firstName, lastName, dob, avatar, firstName+string(rune(i+65)), aboutMe, isPublic,
        )
        if err != nil {
            return nil, err
        }
        
        id, err := res.LastInsertId()
        if err != nil {
            return nil, err
        }
        userIDs = append(userIDs, id)
    }
    
    return userIDs, nil
}

func (s *Seeder) seedFollowers(userIDs []int64) error {
    // Create a map to track existing follower relationships
    relationships := make(map[string]bool)
    
    for _, userID := range userIDs {
        // Each user follows 3-10 other users
        followCount := rand.Intn(8) + 3
        attempts := 0
        maxAttempts := 20 // Prevent infinite loops
        
        for i := 0; i < followCount && attempts < maxAttempts; attempts++ {
            followerID := userIDs[rand.Intn(len(userIDs))]
            
            // Skip if user would follow themselves
            if followerID == userID {
                continue
            }
            
            // Create a unique key for this relationship
            relationshipKey := fmt.Sprintf("%d-%d", userID, followerID)
            
            // Skip if this relationship already exists
            if relationships[relationshipKey] {
                continue
            }
            
            status := "accepted"
            if rand.Intn(10) == 0 { // 10% chance of pending
                status = "pending"
            }
            
            _, err := s.db.Exec(
                "INSERT INTO followers (user_id, follower_id, status) VALUES (?, ?, ?)",
                userID, followerID, status,
            )
            if err != nil {
                return err
            }
            
            // Mark this relationship as existing
            relationships[relationshipKey] = true
            i++ // Only increment when we actually create a relationship
        }
    }
    return nil
}

func (s *Seeder) seedPosts(userIDs []int64, count int) ([]int64, error) {
	contents := []string{
		"Just had a great day at the beach! 🏖️",
		"Working on a new project. Stay tuned for updates!",
		"Happy birthday to me! 🎉",
		"Check out this amazing view from my hike today!",
		"Just finished reading an incredible book. Highly recommend!",
		"Life is what happens when you're busy making other plans.",
		"Enjoying a quiet evening at home. 🏡",
		"Can't believe it's already December!",
		"Just adopted a new puppy! Meet Max! 🐶",
		"Another productive day at work. Feeling accomplished!",
	}
	images := []string{
		"https://picsum.photos/id/10/800/600",
		"https://picsum.photos/id/11/800/600",
		"https://picsum.photos/id/12/800/600",
		"https://picsum.photos/id/13/800/600",
		"https://picsum.photos/id/14/800/600",
	}
	privacies := []string{"public", "private", "almost_private"}
	
	var postIDs []int64
	
	for i := 0; i < count; i++ {
		userID := userIDs[rand.Intn(len(userIDs))]
		content := contents[rand.Intn(len(contents))]
		image := ""
		if i < 5 || rand.Intn(2) == 1 { // newest 5 posts always get an image
			image = images[rand.Intn(len(images))]
		}
		privacy := privacies[rand.Intn(len(privacies))]
		
		createdAt := time.Now().Add(-time.Duration(i*137+rand.Intn(60)) * time.Minute)
		res, err := s.db.Exec(
			"INSERT INTO posts (user_id, content, image, privacy, created_at) VALUES (?, ?, ?, ?, ?)",
			userID, content, image, privacy, createdAt,
		)
		if err != nil {
			return nil, err
		}
		
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		postIDs = append(postIDs, id)
		
		// For almost_private posts, add 1-3 recipients
		if privacy == "almost_private" {
			recipientCount := rand.Intn(3) + 1
			for j := 0; j < recipientCount; j++ {
				recipientID := userIDs[rand.Intn(len(userIDs))]
				if recipientID == userID {
					continue // Don't add yourself as recipient
				}
				
				_, err := s.db.Exec(
					"INSERT INTO post_recipients (post_id, user_id) VALUES (?, ?)",
					id, recipientID,
				)
				if err != nil {
					return nil, err
				}
			}
		}
	}
	
	return postIDs, nil
}

func (s *Seeder) seedComments(userIDs []int64, postIDs []int64, count int) error {
	comments := []string{
		"Great post! 👍",
		"Thanks for sharing!",
		"I totally agree with this!",
		"Wow, that's amazing!",
		"Can't wait to see more!",
		"Interesting perspective!",
		"Beautiful photo! 📸",
		"Happy birthday! 🎂",
		"Congratulations! 🎉",
		"Thinking of you! 💭",
	}
	
	for i := 0; i < count; i++ {
		userID := userIDs[rand.Intn(len(userIDs))]
		postID := postIDs[rand.Intn(len(postIDs))]
		content := comments[rand.Intn(len(comments))]
		
		_, err := s.db.Exec(
			"INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)",
			postID, userID, content,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Seeder) seedGroups(userIDs []int64, count int) ([]int64, error) {
	names := []string{
		"Tech Enthusiasts",
		"Book Club",
		"Travel Buddies",
		"Food Lovers",
		"Photography Group",
		"Fitness Community",
		"Music Fans",
		"Movie Buffs",
		"Artists Collective",
		"Entrepreneurs Network",
	}
	descriptions := []string{
		"A group for people who love technology and innovation.",
		"Discussing our favorite books and discovering new ones.",
		"Sharing travel tips and experiences from around the world.",
		"All about delicious food and great recipes.",
		"Showcasing and discussing photography techniques.",
		"Supporting each other in our fitness journeys.",
		"Discovering and sharing great music.",
		"Talking about movies old and new.",
		"A space for artists to share their work and ideas.",
		"Connecting entrepreneurs and sharing business insights.",
	}
	
	var groupIDs []int64
	
	for i := 0; i < count; i++ {
		creatorID := userIDs[rand.Intn(len(userIDs))]
		name := names[rand.Intn(len(names))]
		description := descriptions[rand.Intn(len(descriptions))]
		
		// All groups are public
		res, err := s.db.Exec(
			"INSERT INTO groups (name, description, creator_id, is_public) VALUES (?, ?, ?, ?)",
			name, description, creatorID, true, // Set is_public to true
		)
		if err != nil {
			return nil, err
		}
		
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		groupIDs = append(groupIDs, id)
	}
	
	return groupIDs, nil
}

func (s *Seeder) seedGroupMembers(groupIDs []int64, userIDs []int64) error {
    // Create a map to track existing group memberships
    memberships := make(map[string]bool)
    
    for _, groupID := range groupIDs {
        // Get the group creator
        var creatorID int64
        err := s.db.QueryRow("SELECT creator_id FROM groups WHERE id = ?", groupID).Scan(&creatorID)
        if err != nil {
            return err
        }
        
        // Add creator as accepted member
        _, err = s.db.Exec(
            "INSERT INTO group_members (group_id, user_id, status) VALUES (?, ?, ?)",
            groupID, creatorID, "accepted",
        )
        if err != nil {
            return err
        }
        
        // Mark this membership as existing
        memberships[fmt.Sprintf("%d-%d", groupID, creatorID)] = true
        
        // Each group has 5-15 members (including creator)
        memberCount := rand.Intn(11) + 5
        attempts := 0
        maxAttempts := 30
        
        for i := 1; i < memberCount && attempts < maxAttempts; attempts++ {
            userID := userIDs[rand.Intn(len(userIDs))]
            
            // Skip if user is the creator (already added)
            if userID == creatorID {
                continue
            }
            
            // Create a unique key for this membership
            membershipKey := fmt.Sprintf("%d-%d", groupID, userID)
            
            // Skip if this membership already exists
            if memberships[membershipKey] {
                continue
            }
            
            status := "accepted"
            if rand.Intn(10) == 0 { // 10% chance of pending
                status = "pending"
            } else if rand.Intn(10) == 0 { // 10% chance of invited
                status = "invited"
            }
            
            _, err := s.db.Exec(
                "INSERT INTO group_members (group_id, user_id, status) VALUES (?, ?, ?)",
                groupID, userID, status,
            )
            if err != nil {
                return err
            }
            
            // Mark this membership as existing
            memberships[membershipKey] = true
            i++ // Only increment when we actually create a membership
        }
    }
    return nil
}

func (s *Seeder) seedGroupInvitations(groupIDs []int64, userIDs []int64) error {
    // Create a map to track existing invitations
    invitations := make(map[string]bool)
    
    for _, groupID := range groupIDs {
        // Each group has 2-5 invitations
        invitationCount := rand.Intn(4) + 2
        attempts := 0
        maxAttempts := 20
        
        for i := 0; i < invitationCount && attempts < maxAttempts; attempts++ {
            // Get a random inviter (must be a member of the group)
            var inviterID int64
            err := s.db.QueryRow(`
                SELECT user_id FROM group_members 
                WHERE group_id = ? AND status = 'accepted' 
                ORDER BY RANDOM() LIMIT 1
            `, groupID).Scan(&inviterID)
            
            if err != nil {
                continue
            }
            
            // Get a random invitee (not already in the group)
            inviteeID := userIDs[rand.Intn(len(userIDs))]
            
            // Skip if invitee is already in the group
            var count int
            err = s.db.QueryRow(`
                SELECT COUNT(*) FROM group_members 
                WHERE group_id = ? AND user_id = ?
            `, groupID, inviteeID).Scan(&count)
            
            if err != nil || count > 0 {
                continue
            }
            
            // Create a unique key for this invitation
            invitationKey := fmt.Sprintf("%d-%d", groupID, inviteeID)
            
            // Skip if this invitation already exists
            if invitations[invitationKey] {
                continue
            }
            
            status := "pending"
            if rand.Intn(10) == 0 { // 10% chance of being accepted
                status = "accepted"
                // Add user to group if accepted
                _, err = s.db.Exec(
                    "INSERT INTO group_members (group_id, user_id, status) VALUES (?, ?, ?)",
                    groupID, inviteeID, "accepted",
                )
                if err != nil {
                    continue
                }
            } else if rand.Intn(10) == 0 { // 10% chance of being declined
                status = "declined"
            }
            
            _, err = s.db.Exec(
                "INSERT INTO group_invitations (group_id, inviter_id, invitee_id, status) VALUES (?, ?, ?, ?)",
                groupID, inviterID, inviteeID, status,
            )
            if err != nil {
                return err
            }
            
            // Mark this invitation as existing
            invitations[invitationKey] = true
            i++ // Only increment when we actually create an invitation
        }
    }
    return nil
}

func (s *Seeder) seedGroupJoinRequests(groupIDs []int64, userIDs []int64) error {
    // Create a map to track existing join requests
    requests := make(map[string]bool)
    
    for _, groupID := range groupIDs {
        // Each group has 1-3 join requests
        requestCount := rand.Intn(3) + 1
        attempts := 0
        maxAttempts := 15
        
        for i := 0; i < requestCount && attempts < maxAttempts; attempts++ {
            // Get a random user (not already in the group)
            userID := userIDs[rand.Intn(len(userIDs))]
            
            // Skip if user is already in the group
            var count int
            err := s.db.QueryRow(`
                SELECT COUNT(*) FROM group_members 
                WHERE group_id = ? AND user_id = ?
            `, groupID, userID).Scan(&count)
            
            if err != nil || count > 0 {
                continue
            }
            
            // Create a unique key for this request
            requestKey := fmt.Sprintf("%d-%d", groupID, userID)
            
            // Skip if this request already exists
            if requests[requestKey] {
                continue
            }
            
            status := "pending"
            if rand.Intn(10) == 0 { // 10% chance of being approved
                status = "approved"
                // Add user to group if approved
                _, err = s.db.Exec(
                    "INSERT INTO group_members (group_id, user_id, status) VALUES (?, ?, ?)",
                    groupID, userID, "accepted",
                )
                if err != nil {
                    continue
                }
            } else if rand.Intn(10) == 0 { // 10% chance of being rejected
                status = "rejected"
            }
            
            _, err = s.db.Exec(
                "INSERT INTO group_join_requests (group_id, user_id, status) VALUES (?, ?, ?)",
                groupID, userID, status,
            )
            if err != nil {
                return err
            }
            
            // Mark this request as existing
            requests[requestKey] = true
            i++ // Only increment when we actually create a request
        }
    }
    return nil
}

func (s *Seeder) seedGroupPosts(groupIDs []int64, userIDs []int64, count int) error {
	contents := []string{
		"Group meeting this Friday at 7pm!",
		"Check out this interesting article I found!",
		"Who's up for a group outing next weekend?",
		"Welcome to all our new members!",
		"Reminder about our group rules and guidelines.",
		"Let's discuss our next book selection.",
		"Great discussion today everyone!",
		"Sharing some photos from our last event.",
		"Looking for volunteers to help organize.",
		"Happy holidays to all our members!",
	}
	images := []string{
		"https://picsum.photos/id/20/800/600",
		"https://picsum.photos/id/21/800/600",
		"https://picsum.photos/id/22/800/600",
		"https://picsum.photos/id/23/800/600",
		"https://picsum.photos/id/24/800/600",
	}
	
	for i := 0; i < count; i++ {
		groupID := groupIDs[rand.Intn(len(groupIDs))]
		
		// Get a random user who is a member of this group
		var userID int64
		err := s.db.QueryRow(`
			SELECT user_id FROM group_members 
			WHERE group_id = ? AND status = 'accepted' 
			ORDER BY RANDOM() LIMIT 1
		`, groupID).Scan(&userID)
		
		if err != nil {
			continue
		}
		
		content := contents[rand.Intn(len(contents))]
		image := ""
		if rand.Intn(2) == 1 { // 50% chance of having an image
			image = images[rand.Intn(len(images))]
		}
		
		_, err = s.db.Exec(
			"INSERT INTO group_posts (group_id, user_id, content, image) VALUES (?, ?, ?, ?)",
			groupID, userID, content, image,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Seeder) seedMessages(userIDs []int64, count int) error {
	messages := []string{
		"Hey, how are you doing?",
		"Can we meet tomorrow?",
		"Did you see the news?",
		"Thanks for your help!",
		"Let me know when you're free.",
		"What do you think about this?",
		"Happy birthday!",
		"Check out this link!",
		"Are you coming to the event?",
		"See you soon!",
	}
	
	for i := 0; i < count; i++ {
		senderID := userIDs[rand.Intn(len(userIDs))]
		
		// 70% chance of direct message, 30% chance of group message
		if rand.Intn(10) < 7 {
			receiverID := userIDs[rand.Intn(len(userIDs))]
			if receiverID == senderID {
				continue // Don't message yourself
			}
			
			content := messages[rand.Intn(len(messages))]
			
			_, err := s.db.Exec(
				"INSERT INTO messages (sender_id, receiver_id, content) VALUES (?, ?, ?)",
				senderID, receiverID, content,
			)
			if err != nil {
				return err
			}
		} else {
			// For group messages, we'd need to select a random group
			// But since groups are created randomly, we'll skip group messages for now
			continue
		}
	}
	return nil
}

func (s *Seeder) seedNotifications(userIDs []int64, count int) error {
	types := []string{
		"follow",
		"like",
		"comment",
		"mention",
		"group_invite",
		"group_join_request",
	}
	contents := []string{
		"started following you",
		"liked your post",
		"commented on your post",
		"mentioned you in a post",
		"invited you to join a group",
		"requested to join your group",
	}
	
	for i := 0; i < count; i++ {
		userID := userIDs[rand.Intn(len(userIDs))]
		fromUserID := userIDs[rand.Intn(len(userIDs))]
		if fromUserID == userID {
			continue // Don't notify yourself
		}
		
		index := rand.Intn(len(types))
		notificationType := types[index]
		content := contents[index]
		
		// For group-related notifications, add a group ID
		var groupID *int64
		if notificationType == "group_invite" || notificationType == "group_join_request" {
			// Get a random group
			var gID int64
			err := s.db.QueryRow("SELECT id FROM groups ORDER BY RANDOM() LIMIT 1").Scan(&gID)
			if err == nil {
				groupID = &gID
			}
		}
		
		if groupID != nil {
			_, err := s.db.Exec(
				"INSERT INTO notifications (user_id, from_user_id, group_id, type, content) VALUES (?, ?, ?, ?, ?)",
				userID, fromUserID, *groupID, notificationType, content,
			)
			if err != nil {
				return err
			}
		} else {
			_, err := s.db.Exec(
				"INSERT INTO notifications (user_id, from_user_id, type, content) VALUES (?, ?, ?, ?)",
				userID, fromUserID, notificationType, content,
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Seeder) seedEvents(groupIDs []int64, userIDs []int64, count int) error {
	titles := []string{
		"Weekly Meeting",
		"Book Discussion",
		"Group Hike",
		"Potluck Dinner",
		"Movie Night",
		"Game Night",
		"Workshop",
		"Conference Call",
		"Birthday Party",
		"Networking Event",
	}
	descriptions := []string{
		"Join us for our regular weekly meeting.",
		"Let's discuss this month's book selection.",
		"Exploring nature together on a beautiful hike.",
		"Bring your favorite dish to share with the group.",
		"Watching a classic movie together.",
		"Board games, card games, and fun for everyone.",
		"Learn new skills at our workshop.",
		"Monthly conference call for all members.",
		"Celebrating a member's birthday!",
		"Connect with other professionals in our field.",
	}
	
	for i := 0; i < count; i++ {
		groupID := groupIDs[rand.Intn(len(groupIDs))]
		
		// Get a random user who is a member of this group
		var creatorID int64
		err := s.db.QueryRow(`
			SELECT user_id FROM group_members 
			WHERE group_id = ? AND status = 'accepted' 
			ORDER BY RANDOM() LIMIT 1
		`, groupID).Scan(&creatorID)
		
		if err != nil {
			continue
		}
		
		title := titles[rand.Intn(len(titles))]
		description := descriptions[rand.Intn(len(descriptions))]
		
		// Event time between now and 30 days from now
		eventTime := time.Now().Add(time.Duration(rand.Intn(30*24)) * time.Hour)
		
		_, err = s.db.Exec(
			"INSERT INTO events (group_id, creator_id, title, description, event_time) VALUES (?, ?, ?, ?, ?)",
			groupID, creatorID, title, description, eventTime,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Seeder) seedEventResponses(groupIDs []int64, userIDs []int64) error {
	for _, groupID := range groupIDs {
		// Get all events for this group
		rows, err := s.db.Query("SELECT id FROM events WHERE group_id = ?", groupID)
		if err != nil {
			return err
		}
		defer rows.Close()
		
		var eventIDs []int64
		for rows.Next() {
			var eventID int64
			if err := rows.Scan(&eventID); err != nil {
				return err
			}
			eventIDs = append(eventIDs, eventID)
		}
		
		// For each event, get group members and add responses
		for _, eventID := range eventIDs {
			// Get all members of this group
			memberRows, err := s.db.Query(`
				SELECT user_id FROM group_members 
				WHERE group_id = ? AND status = 'accepted'
			`, groupID)
			if err != nil {
				return err
			}
			defer memberRows.Close()
			
			var memberIDs []int64
			for memberRows.Next() {
				var memberID int64
				if err := memberRows.Scan(&memberID); err != nil {
					return err
				}
				memberIDs = append(memberIDs, memberID)
			}
			
			// Add responses for some members
			for _, memberID := range memberIDs {
				// Only add responses for some members (70% chance)
				if rand.Intn(10) < 7 {
					response := "going"
					if rand.Intn(10) < 3 { // 30% chance of not going
						response = "not_going"
					}
					
					_, err := s.db.Exec(
						"INSERT OR IGNORE INTO event_responses (event_id, user_id, response) VALUES (?, ?, ?)",
						eventID, memberID, response,
					)
					if err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}