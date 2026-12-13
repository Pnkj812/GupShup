package webrtc

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v3"

	"gupshup/pkg/chat"
)

var (
	RoomsLock sync.RWMutex
	Rooms     map[string]*Room
	Streams   map[string]*Room
)

// commented this out
// browser is trying to connect to stun:turn.localhost:3478
// browser is trying to find a TURN server on my local machine, which obviously doesn't exist

// var (
// 	turnConfig = webrtc.Configuration{
// 		ICETransportPolicy: webrtc.ICETransportPolicyRelay, // forces turn, instead use ICETransportPolicyAll
// 		ICEServers: []webrtc.ICEServer{
// 			{

// 				URLs: []string{"stun:turn.localhost:3478"},
// 			},
// 			{

// 				URLs: []string{"turn:turn.localhost:3478"},

// 				Username: "akhil",

// 				Credential:     "sharma",
// 				CredentialType: webrtc.ICECredentialTypePassword,
// 			},
// 		},
// 	}
// )

// replacing the above TURN config with a public STUN server
// in production WebRTC app, we must run a TURN server
// as Browser A -> TURN server (public) -> Browser B

// A STUN server only helps a client discover its public IP and port
// but many users are behind strcit NAT types
// If either peer is behind symmetric NAT, direct connection fails

// Real WebRTC apps always configure both STUN and TURN.

// what i will do later:
// Browser
//    ↓
// STUN (discover IP) try direct connection
//    ↓
// Try P2P stun
//    ↓
// If fails → TURN relay

// var (
// 	turnConfig = webrtc.Configuration{
// 		ICEServers: []webrtc.ICEServer{
// 			{
// 				URLs: []string{
// 					"stun:stun.l.google.com:19302", // this is google public stun server
// 				},
// 			},
// 		},
// 	}
// )

// deployed the turn server on Metered, got credentails that allow app to relay servers
// Now if direct P2P fails, the video/audio goes
// Browser A → TURN Server → Browser B, so the media stream can still connect and users can see each other.

// ice server array recievd from metered
// uploading all the things on render
var turnConfig = webrtc.Configuration{
	ICEServers: []webrtc.ICEServer{
		{
			URLs: []string{
				"stun:stun.relay.metered.ca:80",
			},
		},
		{
			URLs: []string{
				"turn:standard.relay.metered.ca:80",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
		{
			URLs: []string{
				"turn:standard.relay.metered.ca:80?transport=tcp",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
		{
			URLs: []string{
				"turn:standard.relay.metered.ca:443",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
		{
			URLs: []string{
				"turns:standard.relay.metered.ca:443?transport=tcp",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
	},
}

type Room struct {
	Peers *Peers
	Hub   *chat.Hub
}

type Peers struct {
	ListLock    sync.RWMutex
	Connections []PeerConnectionState
	TrackLocals map[string]*webrtc.TrackLocalStaticRTP
}

type PeerConnectionState struct {
	PeerConnection   *webrtc.PeerConnection
	Websocket        *ThreadSafeWriter
	NeedsNegotiation bool
}

type ThreadSafeWriter struct {
	Conn  *websocket.Conn
	Mutex sync.Mutex
}

// ConnectionCount returns a consistent snapshot of the active peer count.
func (p *Peers) ConnectionCount() int {
	p.ListLock.RLock()
	defer p.ListLock.RUnlock()

	return len(p.Connections)
}

// RemoveConnection removes a peer immediately when its signalling WebSocket
// disconnects. Waiting for Pion's asynchronous Closed event leaves stale peers
// in the list and makes the viewer count incorrect until the page is reloaded.
func (p *Peers) RemoveConnection(peerConnection *webrtc.PeerConnection) bool {
	p.ListLock.Lock()
	defer p.ListLock.Unlock()

	for i := range p.Connections {
		if p.Connections[i].PeerConnection != peerConnection {
			continue
		}

		p.Connections = append(p.Connections[:i], p.Connections[i+1:]...)
		return true
	}

	return false
}

func (t *ThreadSafeWriter) WriteJSON(v interface{}) error {
	t.Mutex.Lock()
	defer t.Mutex.Unlock()
	defer t.Conn.SetWriteDeadline(time.Time{})

	if err := t.Conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}

	return t.Conn.WriteJSON(v)
}

func (t *ThreadSafeWriter) WriteMessage(messageType int, data []byte) error {
	t.Mutex.Lock()
	defer t.Mutex.Unlock()
	defer t.Conn.SetWriteDeadline(time.Time{})

	if err := t.Conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}

	return t.Conn.WriteMessage(messageType, data)
}

// startWebsocketHeartbeat detects peers whose browser, network, or proxy
// disappears without completing a WebSocket close handshake.
func startWebsocketHeartbeat(c *websocket.Conn, writer *ThreadSafeWriter) func() {
	const (
		pongWait   = 15 * time.Second
		pingPeriod = 5 * time.Second
	)

	stop := make(chan struct{})
	var stopOnce sync.Once

	_ = c.SetReadDeadline(time.Now().Add(pongWait))
	c.SetPongHandler(func(string) error {
		return c.SetReadDeadline(time.Now().Add(pongWait))
	})

	go func() {
		ticker := time.NewTicker(pingPeriod)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := writer.WriteMessage(websocket.PingMessage, nil); err != nil {
					_ = c.Close()
					return
				}
			case <-stop:
				return
			}
		}
	}()

	return func() {
		stopOnce.Do(func() { close(stop) })
	}
}

func (p *Peers) AddTrack(t *webrtc.TrackRemote) *webrtc.TrackLocalStaticRTP {

	p.ListLock.Lock()

	defer func() {
		p.ListLock.Unlock()
		p.SignalPeerConnections()
	}()

	trackLocal, err := webrtc.NewTrackLocalStaticRTP(t.Codec().RTPCodecCapability, t.ID(), t.StreamID())
	if err != nil {
		log.Println(err.Error())
		return nil
	}

	p.TrackLocals[t.ID()] = trackLocal
	for i := range p.Connections {
		p.Connections[i].NeedsNegotiation = true
	}
	return trackLocal
}

func (p *Peers) RemoveTrack(t *webrtc.TrackLocalStaticRTP) {
	p.ListLock.Lock()
	defer func() {
		p.ListLock.Unlock()
		p.SignalPeerConnections()
	}()

	delete(p.TrackLocals, t.ID())
	for i := range p.Connections {
		p.Connections[i].NeedsNegotiation = true
	}
}

func (p *Peers) SignalPeerConnections() {
	p.ListLock.Lock()
	retryNeeded := false

	removePeer := func(index int, reason error) {
		peer := p.Connections[index]
		p.Connections = append(p.Connections[:index], p.Connections[index+1:]...)
		if reason != nil {
			log.Printf("removing unresponsive peer: %v", reason)
		}
		if err := peer.PeerConnection.Close(); err != nil {
			log.Printf("closing unresponsive peer: %v", err)
		}
	}

	for i := 0; i < len(p.Connections); {
		peer := p.Connections[i]
		connectionState := peer.PeerConnection.ConnectionState()
		if connectionState == webrtc.PeerConnectionStateClosed || connectionState == webrtc.PeerConnectionStateFailed {
			removePeer(i, nil)
			continue
		}

		// A second local offer while the first one is awaiting an answer causes
		// have-local-offer collisions. Track changes remain queued in Pion and
		// are negotiated as soon as the answer handler calls this method again.
		if peer.PeerConnection.SignalingState() != webrtc.SignalingStateStable {
			i++
			continue
		}
		if !peer.NeedsNegotiation {
			i++
			continue
		}

		existingSenders := map[string]bool{}
		negotiationFailed := false

		for _, sender := range peer.PeerConnection.GetSenders() {
			if sender.Track() == nil {
				continue
			}

			existingSenders[sender.Track().ID()] = true
			if _, ok := p.TrackLocals[sender.Track().ID()]; !ok {
				if err := peer.PeerConnection.RemoveTrack(sender); err != nil {
					log.Printf("removing peer track: %v", err)
					negotiationFailed = true
					break
				}
			}
		}
		if negotiationFailed {
			retryNeeded = true
			i++
			continue
		}

		for _, receiver := range peer.PeerConnection.GetReceivers() {
			if receiver.Track() != nil {
				existingSenders[receiver.Track().ID()] = true
			}
		}

		for trackID := range p.TrackLocals {
			if _, ok := existingSenders[trackID]; ok {
				continue
			}
			if _, err := peer.PeerConnection.AddTrack(p.TrackLocals[trackID]); err != nil {
				log.Printf("adding peer track: %v", err)
				negotiationFailed = true
				break
			}
		}
		if negotiationFailed {
			retryNeeded = true
			i++
			continue
		}

		offer, err := peer.PeerConnection.CreateOffer(nil)
		if err != nil {
			log.Printf("creating offer: %v", err)
			retryNeeded = true
			i++
			continue
		}
		if err = peer.PeerConnection.SetLocalDescription(offer); err != nil {
			log.Printf("setting local offer: %v", err)
			retryNeeded = true
			i++
			continue
		}

		offerString, err := json.Marshal(offer)
		if err != nil {
			log.Printf("marshalling offer: %v", err)
			retryNeeded = true
			i++
			continue
		}

		if err = peer.Websocket.WriteJSON(&websocketMessage{
			Event: "offer",
			Data:  string(offerString),
		}); err != nil {
			removePeer(i, err)
			continue
		}

		p.Connections[i].NeedsNegotiation = false
		i++
	}

	p.ListLock.Unlock()
	p.DispatchKeyFrame()

	if retryNeeded {
		time.AfterFunc(500*time.Millisecond, p.SignalPeerConnections)
	}
}

func (p *Peers) DispatchKeyFrame() {
	p.ListLock.Lock()
	defer p.ListLock.Unlock()

	for i := range p.Connections {
		for _, receiver := range p.Connections[i].PeerConnection.GetReceivers() {
			if receiver.Track() == nil {
				continue
			}

			_ = p.Connections[i].PeerConnection.WriteRTCP([]rtcp.Packet{
				&rtcp.PictureLossIndication{
					MediaSSRC: uint32(receiver.Track().SSRC()),
				},
			})
		}
	}
}

type websocketMessage struct {
	Event string `json:"event"`
	Data  string `json:"data"`
}
