package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	UserID int
	Conn   *websocket.Conn
	send   chan []byte
}

type Hub struct {
	clients      map[int]*Client
	onlineUsers  map[int]bool // Track online status
	register     chan *Client
	unregister   chan *Client
	mu           sync.RWMutex
}

const (
	EventCreated  = "event_created"
	EventResponse = "event_response"
)

var defaultHub *Hub

func init() {
	defaultHub = &Hub{
		clients:     make(map[int]*Client),
		onlineUsers: make(map[int]bool), // Initialize online users map
		register:    make(chan *Client),
		unregister:  make(chan *Client),
	}
	go defaultHub.Run()
}

func GetHub() *Hub {
	return defaultHub
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			// Close existing connection for same user if any
			if oldClient, exists := h.clients[client.UserID]; exists {
				close(oldClient.send)
			}
			h.clients[client.UserID] = client
			h.onlineUsers[client.UserID] = true // Mark user as online
			h.mu.Unlock()
			
			log.Printf("Client registered: %d", client.UserID)
			go h.listen(client)
			
			// Broadcast online status to all clients
			h.BroadcastOnlineStatus(client.UserID, true)

		case client := <-h.unregister:
			h.mu.Lock()
			if c, ok := h.clients[client.UserID]; ok && c == client {
				if c.send != nil {
					close(c.send)
				}
				delete(h.clients, client.UserID)
				delete(h.onlineUsers, client.UserID) // Remove from online users
				log.Printf("Client unregistered: %d", client.UserID)
				
				// Broadcast offline status to all clients
				h.mu.Unlock()
				h.BroadcastOnlineStatus(client.UserID, false)
			} else {
				h.mu.Unlock()
			}
		}
	}
}

func (h *Hub) listen(client *Client) {
	for message := range client.send {
		err := client.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Write error: %v", err)
			h.unregister <- client
			break
		}
	}
}

// Add online status methods
func (h *Hub) SetUserOnline(userID int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onlineUsers[userID] = true
}

func (h *Hub) SetUserOffline(userID int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.onlineUsers, userID)
}

func (h *Hub) IsUserOnline(userID int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, exists := h.onlineUsers[userID]
	return exists
}

func (h *Hub) GetOnlineUsers() []int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	onlineUsers := make([]int, 0, len(h.onlineUsers))
	for userID := range h.onlineUsers {
		onlineUsers = append(onlineUsers, userID)
	}
	return onlineUsers
}

func (h *Hub) BroadcastOnlineStatus(userID int, online bool) {
	status := "user_offline"
	if online {
		status = "user_online"
	}
	
	message := map[string]interface{}{
		"type": status,
		"userId": userID,
		"onlineUsers": h.GetOnlineUsers(), // Include current online users
	}
	
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling online status: %v", err)
		return
	}
	
	h.BroadcastToAll(data)
}

// Update the BroadcastToAll method to use the clients map
func (h *Hub) BroadcastToAll(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	for _, client := range h.clients {
		select {
		case client.send <- message:
		default:
			log.Printf("Closing connection for user %d", client.UserID)
			close(client.send)
			delete(h.clients, client.UserID)
			delete(h.onlineUsers, client.UserID)
		}
	}
}

func (h *Hub) SendPrivateMessage(senderID, receiverID int, content string, id int64, createdAt time.Time, tempID int64) {
	sender, err := services.GetUserBasicInfo(senderID)
	if err != nil {
		log.Printf("Error fetching sender info: %v", err)
	}

	// Build payload factory so we can tailor per-recipient
	makePayload := func(peerId int) []byte {
		msg := map[string]interface{}{
			"type": "private_message",
			"payload": map[string]interface{}{
				"id":         id,
				"senderId":   senderID,
				"firstName":  sender.FirstName,
				"lastName":   sender.LastName,
				"receiverId": receiverID,
				"peerId":     peerId,                          // <-- normalize thread peer
				"threadKey":  "private:" + fmt.Sprint(peerId), // <-- stable thread key
				"content":    content,
				"createdAt":  createdAt.Format(time.RFC3339),
				"tempId":     tempID,
			},
		}
		b, _ := json.Marshal(msg)
		return b
	}

	// Prepare BOTH payloads:
	//  - for SENDER: peer is the receiver
	//  - for RECEIVER: peer is the sender
	dataForSender := makePayload(receiverID)
	dataForReceiver := makePayload(senderID)

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Deliver to receiver
	if receiverClient, ok := h.clients[receiverID]; ok {
		select {
		case receiverClient.send <- dataForReceiver:
		default:
			close(receiverClient.send)
			delete(h.clients, receiverID)
		}
	}

	// Echo to sender (so they see their own message)
	if senderClient, ok := h.clients[senderID]; ok {
		select {
		case senderClient.send <- dataForSender:
		default:
			close(senderClient.send)
			delete(h.clients, senderID)
		}
	}
}

func (h *Hub) SendGroupMessage(senderID, groupID int, content string, messageID int64, createdAt time.Time, tempID int64) {
	sender, err := services.GetUserBasicInfo(senderID)
	if err != nil {
		log.Printf("Error fetching sender info: %v", err)
	}
	// Get all group member IDs
	memberIDs, err := services.GetGroupMemberIDs(groupID)
	if err != nil {
		log.Printf("Error getting group members: %v", err)
		return
	}

	payload := map[string]interface{}{
		"type": "group_message",
		"payload": map[string]interface{}{
			"id":        messageID,
			"senderId":  senderID,
			"firstName": sender.FirstName, // 👈 added
			"lastName":  sender.LastName,  // 👈 added
			"groupId":   groupID,
			"content":   content,
			"createdAt": createdAt.Format(time.RFC3339),
			"tempId":    tempID,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling group message: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, userID := range memberIDs {
		if client, ok := h.clients[userID]; ok {
			select {
			case client.send <- jsonData:
			default:
				log.Printf("Closing connection for user %d", userID)
				close(client.send)
				delete(h.clients, userID)
			}
		}
	}
}

func (h *Hub) BroadcastEventCreated(ewr *models.EventWithResponses) {
	payload := map[string]interface{}{
		"type":    "event_created",
		"payload": ewr, // full struct with Creator + Responses (names included)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling event_created: %v", err)
		return
	}
	h.BroadcastToGroup(ewr.GroupID, data)
}

func (h *Hub) BroadcastEventResponse(ewr *models.EventWithResponses) {
	payload := map[string]interface{}{
		"type":    "event_response",
		"payload": ewr, // same full payload, frontend will re-render bubble
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling event_response: %v", err)
		return
	}
	h.BroadcastToGroup(ewr.GroupID, data)
}

// Add this method to the Hub struct
func (h *Hub) BroadcastToGroup(groupID int, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	memberIDs, err := services.GetGroupMemberIDs(groupID)
	if err != nil {
		log.Printf("Error getting group members: %v", err)
		return
	}

	for _, uid := range memberIDs {
		if client, ok := h.clients[uid]; ok {
			select {
			case client.send <- message:
			default:
				close(client.send)
				delete(h.clients, uid)
			}
		}
	}
}
func (h *Hub) SendNotification(userID int, notif models.Notification) {
	payload := map[string]interface{}{
		"type":    "notification",
		"payload": notif,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling notification: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	if client, ok := h.clients[userID]; ok {
		select {
		case client.send <- data:
		default:
			log.Printf("Closing websocket connection for user %d (send buffer full)", userID)
			close(client.send)
			delete(h.clients, userID)
		}
	}
}

// Send message to a specific user (for notifications)
func (h *Hub) SendToUser(userID int, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if client, ok := h.clients[userID]; ok {
		select {
		case client.send <- message:
		default:
			log.Printf("Dropping WS message for user %d", userID)
		}
	}
}
