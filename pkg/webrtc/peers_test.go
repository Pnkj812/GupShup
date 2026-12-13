package webrtc

import (
	"testing"

	pion "github.com/pion/webrtc/v3"
)

func TestRemoveConnectionUpdatesCount(t *testing.T) {
	first, err := pion.NewPeerConnection(pion.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	second, err := pion.NewPeerConnection(pion.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	peers := &Peers{
		Connections: []PeerConnectionState{
			{PeerConnection: first},
			{PeerConnection: second},
		},
	}

	if got := peers.ConnectionCount(); got != 2 {
		t.Fatalf("ConnectionCount() = %d, want 2", got)
	}

	if removed := peers.RemoveConnection(first); !removed {
		t.Fatal("RemoveConnection() = false, want true")
	}
	if got := peers.ConnectionCount(); got != 1 {
		t.Fatalf("ConnectionCount() after removal = %d, want 1", got)
	}
	if peers.Connections[0].PeerConnection != second {
		t.Fatal("RemoveConnection() removed the wrong peer")
	}

	if removed := peers.RemoveConnection(first); removed {
		t.Fatal("second RemoveConnection() = true, want false")
	}
}
