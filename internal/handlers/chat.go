package handlers

// handler for chat logic built in pkg/chat
// this is the handler . logic is in the pkg folder
// so server.go is the heart, then we have routes which have handlers and handlers have their logic defined in the pkg folder

import (
	"gupshup/pkg/chat"
	w "gupshup/pkg/webrtc"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

// fiber is a fast web framework for go , fasthttp top build
// Fiber Context (*fiber.Ctx) is an object that contains all information about the HTTP request and
// response and allows handlers to read request data and send responses.

func RoomChat(c *fiber.Ctx) error { // request context from fiber
	return c.Render("chat", fiber.Map{}, "layouts/main")
}

// both functions attach a WebSocket user to a chat hub
// but RoomChatWebsocket joins an existing room chat
// while StreamChatWebsocket may create and start a new chat hub for a stream before connecting the user

func RoomChatWebsocket(c *websocket.Conn) { // connect the user to chat for a specific room
	uuid := c.Params("uuid")
	if uuid == "" {
		return
	}

	w.RoomsLock.Lock() // for the chat room , find room safely using a lock
	// now only one goutine can access room
	room := w.Rooms[uuid] // each room has its own uuid in the chat logic
	w.RoomsLock.Unlock()

	if room == nil {
		return
	}

	if room.Hub == nil {
		return
	}

	chat.PeerChatConn(c.Conn, room.Hub) // it is in the client.go file , connect the user to chat system
}

func StreamChatWebsocket(c *websocket.Conn) { // connects the user to the stream and create hub if needed
	suuid := c.Params("suuid")

	if suuid == "" {
		return
	}

	w.RoomsLock.Lock()

	if stream, ok := w.Streams[suuid]; ok {

		w.RoomsLock.Unlock()

		if stream.Hub == nil {
			hub := chat.NewHub()
			stream.Hub = hub
			go hub.Run()

			// go hub.Run() starts the chat hub’s message handling
			// loop in a background goroutine so it can manage clients
			// and broadcasts concurrently without blocking the server
			// as hub has to do many things - 4
		}

		chat.PeerChatConn(c.Conn, stream.Hub) // make connection
		return
	}
	w.RoomsLock.Unlock()
}

// imp read ->
// without locking, multiple goroutines accessing the room map can cause server crashes,
// inconsistent room states, lost video streams, or users joining invalid rooms in a video calling application
