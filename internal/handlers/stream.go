package handlers

import (
	"fmt"
	w "gupshup/pkg/webrtc"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

func Stream(c *fiber.Ctx) error { // serves the streaming page fr the users if it exists

	suuid := c.Params("suuid")

	if suuid == "" { // if suuid is empty
		c.Status(400)
		return nil
	}

	ws := "ws"
	if c.Protocol() == "https" {
		ws = "wss"
	}

	// 	ws → normal WebSocket (development)
	//  wss → secure WebSocket (production)

	w.RoomsLock.Lock()

	if _, ok := w.Streams[suuid]; ok { // checks the streams map to check if stream is active
		w.RoomsLock.Unlock()
		return c.Render("stream", fiber.Map{
			"StreamWebsocketAddr": fmt.Sprintf("%s://%s/stream/%s/websocket", ws, c.Hostname(), suuid),        // 1.videostreamsocket
			"ChatWebsocketAddr":   fmt.Sprintf("%s://%s/stream/%s/chat/websocket", ws, c.Hostname(), suuid),   //2. chat socket
			"ViewerWebsocketAddr": fmt.Sprintf("%s://%s/stream/%s/viewer/websocket", ws, c.Hostname(), suuid), //3. viewer count socket
			"TURNUsername":        os.Getenv("TURN_USERNAME"),
			"TURNPassword":        os.Getenv("TURN_PASSWORD"),
			"Type":                "stream",
		}, "layouts/main")
	}

	w.RoomsLock.Unlock()

	return c.Render("stream", fiber.Map{ // sends websocket url to the frontend
		"NoStream": "true",
		"Leave":    "true",
		// if stream does not exist show stream not avaiablbe in frontend
	}, "layouts/main")
}

func StreamWebsocket(c *websocket.Conn) {
	suuid := c.Params("suuid")
	if suuid == "" {
		return
	}

	w.RoomsLock.Lock()
	if stream, ok := w.Streams[suuid]; ok {
		w.RoomsLock.Unlock()
		w.StreamConn(c, stream.Peers)
		return
	}
	w.RoomsLock.Unlock()
}

func StreamViewerWebsocket(c *websocket.Conn) {
	suuid := c.Params("suuid")
	if suuid == "" {
		return
	}

	w.RoomsLock.Lock()
	if stream, ok := w.Streams[suuid]; ok {
		w.RoomsLock.Unlock()
		viewerConn(c, stream.Peers)
		return
	}
	w.RoomsLock.Unlock()
}

func viewerConn(c *websocket.Conn, p *w.Peers) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	defer c.Close()

	for {
		select {
		case <-ticker.C:
			if err := c.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
				return
			}
			w, err := c.Conn.NextWriter(websocket.TextMessage)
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
