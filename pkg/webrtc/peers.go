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
				"turn:global.relay.metered.ca:80",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
		{
			URLs: []string{
				"turn:global.relay.metered.ca:80?transport=tcp",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
		{
			URLs: []string{
				"turn:global.relay.metered.ca:443",
			},
			Username:   os.Getenv("TURN_USERNAME"),
			Credential: os.Getenv("TURN_PASSWORD"),
		},
		{
			URLs: []string{
				"turns:global.relay.metered.ca:443?transport=tcp",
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
	PeerConnection *webrtc.PeerConnection
	Websocket      *ThreadSafeWriter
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

	return t.Conn.WriteJSON(v)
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
	return trackLocal
}

func (p *Peers) RemoveTrack(t *webrtc.TrackLocalStaticRTP) {
	p.ListLock.Lock()
	defer func() {
		p.ListLock.Unlock()
		p.SignalPeerConnections()
	}()

	delete(p.TrackLocals, t.ID())
}

func (p *Peers) SignalPeerConnections() {
	p.ListLock.Lock()
	defer func() {
		p.ListLock.Unlock()
		p.DispatchKeyFrame()
	}()

	attemptSync := func() (tryAgain bool) {
		for i := range p.Connections {
			if p.Connections[i].PeerConnection.ConnectionState() == webrtc.PeerConnectionStateClosed {
				p.Connections = append(p.Connections[:i], p.Connections[i+1:]...)
				log.Println("a", p.Connections)
				return true
			}

			existingSenders := map[string]bool{}
			for _, sender := range p.Connections[i].PeerConnection.GetSenders() {
				if sender.Track() == nil {
					continue
				}

				existingSenders[sender.Track().ID()] = true

				if _, ok := p.TrackLocals[sender.Track().ID()]; !ok {
					if err := p.Connections[i].PeerConnection.RemoveTrack(sender); err != nil {
						return true
					}
				}
			}

			for _, receiver := range p.Connections[i].PeerConnection.GetReceivers() {
				if receiver.Track() == nil {
					continue
				}

				existingSenders[receiver.Track().ID()] = true
			}

			for trackID := range p.TrackLocals {
				if _, ok := existingSenders[trackID]; !ok {
					if _, err := p.Connections[i].PeerConnection.AddTrack(p.TrackLocals[trackID]); err != nil {
						return true
					}
				}
			}

			offer, err := p.Connections[i].PeerConnection.CreateOffer(nil)
			if err != nil {
				return true
			}

			if err = p.Connections[i].PeerConnection.SetLocalDescription(offer); err != nil {
				return true
			}

			offerString, err := json.Marshal(offer)
			if err != nil {
				return true
			}

			if err = p.Connections[i].Websocket.WriteJSON(&websocketMessage{
				Event: "offer",
				Data:  string(offerString),
			}); err != nil {
				return true
			}
		}

		return
	}

	for syncAttempt := 0; ; syncAttempt++ {
		if syncAttempt == 25 {
			go func() {
				time.Sleep(time.Second * 3)
				p.SignalPeerConnections()
			}()
			return
		}

		if !attemptSync() {
			break
		}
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
