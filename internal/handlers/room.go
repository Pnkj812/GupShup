package handlers

import (
	"crypto/sha256"
	"fmt"
	"gupshup/pkg/chat"
	w "gupshup/pkg/webrtc"
	"os"
	"time"

	guuid "github.com/google/uuid"
	"github.com/pion/webrtc/v3"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

func RoomCreate(c *fiber.Ctx) error {
	return c.Redirect(fmt.Sprintf("/room/%s", guuid.New().String()))
}

func Room(c *fiber.Ctx) error {

	uuid := c.Params("uuid") // get room id

	if uuid == "" { // no room id, return 400
		c.Status(400)
		return nil
	}

	ws := "ws"
	if c.Protocol() == "https" {
		ws = "wss"
	}

	uuid, suuid, _ := createOrGetRoom(uuid)

	return c.Render("peer", fiber.Map{

		// important URLs
		// these are sent to the frontend page
		// sprintf here actually structurise these and repalces these with actual variables

		"RoomWebsocketAddr":   fmt.Sprintf("%s://%s/room/%s/websocket", ws, c.Hostname(), uuid),
		"RoomLink":            fmt.Sprintf("%s://%s/room/%s", c.Protocol(), c.Hostname(), uuid),
		"ChatWebsocketAddr":   fmt.Sprintf("%s://%s/room/%s/chat/websocket", ws, c.Hostname(), uuid),
		"ViewerWebsocketAddr": fmt.Sprintf("%s://%s/room/%s/viewer/websocket", ws, c.Hostname(), uuid),
		"StreamLink":          fmt.Sprintf("%s://%s/stream/%s", c.Protocol(), c.Hostname(), suuid),
		"TURNUsername":        os.Getenv("TURN_USERNAME"),
		"TURNPassword":        os.Getenv("TURN_PASSWORD"),
		"Type":                "room",
	}, "layouts/main") // renders the web page and sends websocket url to the frontend
}

func RoomWebsocket(c *websocket.Conn) {
	uuid := c.Params("uuid")
	if uuid == "" {
		return
	}

	_, _, room := createOrGetRoom(uuid)
	w.RoomConn(c, room.Peers)
}

func createOrGetRoom(uuid string) (string, string, *w.Room) { // creates a new video room if it dosent exist or return the existing one

	// for safe access to shared maps, as multiple gorotuines use them
	w.RoomsLock.Lock()
	defer w.RoomsLock.Unlock()

	h := sha256.New() // hash the uuid
	h.Write([]byte(uuid))
	suuid := fmt.Sprintf("%x", h.Sum(nil)) // secure uuid -> suuid

	// uuid  → abc123
	// suuid → e99a18c428cb38d5f260853678922e03...

	if room := w.Rooms[uuid]; room != nil {
		if _, ok := w.Streams[suuid]; !ok {
			w.Streams[suuid] = room
		}
		return uuid, suuid, room
	}

	hub := chat.NewHub() // create a hub
	p := &w.Peers{}      // peers

	p.TrackLocals = make(map[string]*webrtc.TrackLocalStaticRTP)
	// It creates a map to store WebRTC media tracks for each peer in the room.

	// TrackLocalStaticRTP is
	// From Pion WebRTC
	// It represents a local media track that sends RTP packets to connected peers.
	// Examples: camera video microphone audio screen share

	// why?
	// In a video call app, when a new user joins:
	// Their media track is stored
	// Server forwards that track to other peers

	room := &w.Room{
		Peers: p,   // peers-> video/audio connection
		Hub:   hub, // hub-> chat section
	}

	w.Rooms[uuid] = room
	w.Streams[suuid] = room

	go hub.Run()

	return uuid, suuid, room
}

func RoomViewerWebsocket(c *websocket.Conn) {

	uuid := c.Params("uuid")

	if uuid == "" {
		return
	}

	_, _, room := createOrGetRoom(uuid)
	roomViewerConn(c, room.Peers)
}

func roomViewerConn(c *websocket.Conn, p *w.Peers) {

	//  this function runs a loop that sends the current number
	//  of connected peers in the room to the viewer via WebSocket every second.

	ticker := time.NewTicker(1 * time.Second) // each 1 second
	defer ticker.Stop()
	defer c.Close() // close the websocket connection

	for {
		select {
		case <-ticker.C:
			if err := c.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
				return
			}
			w, err := c.Conn.NextWriter(websocket.TextMessage) // creates a websocket writer to send a msg
			if err != nil {
				return
			}
			if _, err := w.Write([]byte(fmt.Sprintf("%d", p.ConnectionCount()))); err != nil {
				w.Close()
				return
			}
			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

type websocketMessage struct {
	Event string `json:"event"`
	Data  string `json:"data"`
}
