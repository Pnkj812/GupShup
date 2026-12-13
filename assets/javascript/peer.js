let pageIsLeaving = false;

function copyToClipboard(text) {
    if (navigator.clipboard) {
        return navigator.clipboard.writeText(text);
    }
    var textarea = document.createElement("textarea");
    textarea.textContent = text;
    textarea.style.position = "fixed";
    document.body.appendChild(textarea);
    textarea.select();
    try {
        document.execCommand("copy");
    } catch (ex) {
        console.warn("Copy to clipboard failed.", ex);
    } finally {
        document.body.removeChild(textarea);
    }
}

document.addEventListener('DOMContentLoaded', () => {
    (document.querySelectorAll('.notification .delete') || []).forEach(($delete) => {
        const $notification = $delete.parentNode;
        $delete.addEventListener('click', () => {
            $notification.style.display = 'none';
        });
    });
});

function connect(stream) {
    document.getElementById('peers').style.display = 'block';
    document.getElementById('chat').style.display = 'flex';
    document.getElementById('noperm').style.display = 'none';

    // Notify the page about the local stream (for mute controls)
    if (window.onLocalStream) window.onLocalStream(stream);

    let pc = new RTCPeerConnection({
        iceServers: [
            { urls: "stun:stun.relay.metered.ca:80" },
            {
                urls: "turn:standard.relay.metered.ca:80",
                username: "141ab927b7c2666557a782fb",
                credential: "sLTCAAKNcb0NsJg+"
            },
            {
                urls: "turn:standard.relay.metered.ca:80?transport=tcp",
                username: "141ab927b7c2666557a782fb",
                credential: "sLTCAAKNcb0NsJg+"
            },
            {
                urls: "turn:standard.relay.metered.ca:443",
                username: "141ab927b7c2666557a782fb",
                credential: "sLTCAAKNcb0NsJg+"
            },
            {
                urls: "turns:standard.relay.metered.ca:443?transport=tcp",
                username: "141ab927b7c2666557a782fb",
                credential: "sLTCAAKNcb0NsJg+"
            }
        ]
    });

    pc.ontrack = function (event) {
        if (event.track.kind === 'audio') return;

        var col = document.createElement("div");
        col.className = "peer";

        var el = document.createElement(event.track.kind);
        el.srcObject = event.streams[0];
        el.setAttribute("controls", "true");
        el.setAttribute("autoplay", "true");
        el.setAttribute("playsinline", "true");
        col.appendChild(el);

        var label = document.createElement("div");
        label.className = "peer-label";
        label.textContent = "Peer";
        col.appendChild(label);

        document.getElementById('noone').style.display = 'none';
        document.getElementById('nocon').style.display = 'none';
        document.getElementById('videos').appendChild(col);

        event.track.onmute = function () { el.play(); };

        event.streams[0].onremovetrack = ({ track }) => {
            if (el.parentNode) el.parentNode.remove();
            if (document.getElementById('videos').childElementCount <= 2) {
                document.getElementById('noone').style.display = 'flex';
            }
        };
    };

    stream.getTracks().forEach(track => pc.addTrack(track, stream));

    let ws = new WebSocket(RoomWebsocketAddr);
    const closeOnPageExit = function () {
        pageIsLeaving = true;
        if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
            ws.close(1000, "page closed");
        }
    };
    window.addEventListener('pagehide', closeOnPageExit, { once: true });

    let remoteDescriptionSet = false;
    let answerSent = false;
    const pendingRemoteCandidates = [];
    const pendingLocalCandidates = [];

    pc.onicecandidate = e => {
        if (!e.candidate) return;
        if (!answerSent || ws.readyState !== WebSocket.OPEN) {
            pendingLocalCandidates.push(e.candidate);
            return;
        }
        ws.send(JSON.stringify({ event: 'candidate', data: JSON.stringify(e.candidate) }));
    };

    ws.addEventListener('error', function (event) { console.log('ws error:', event); });

    ws.onclose = function () {
        window.removeEventListener('pagehide', closeOnPageExit);
        console.log("websocket closed");
        pc.close();
        pc = null;
        var pr = document.getElementById('videos');
        while (pr.childElementCount > 2) pr.lastChild.remove();
        document.getElementById('noone').style.display = 'none';
        document.getElementById('nocon').style.display = 'flex';
        if (!pageIsLeaving) {
            setTimeout(function () { connect(stream); }, 1000);
        }
    };

    ws.onmessage = async function (evt) {
        try {
            const msg = JSON.parse(evt.data);
            if (!msg) return console.log('failed to parse msg');

            switch (msg.event) {
                case 'offer': {
                    const offer = JSON.parse(msg.data);
                    if (!offer) return console.log('failed to parse offer');

                    await pc.setRemoteDescription(offer);
                    remoteDescriptionSet = true;

                    while (pendingRemoteCandidates.length) {
                        await pc.addIceCandidate(pendingRemoteCandidates.shift());
                    }

                    const answer = await pc.createAnswer();
                    await pc.setLocalDescription(answer);
                    ws.send(JSON.stringify({ event: 'answer', data: JSON.stringify(answer) }));
                    answerSent = true;

                    while (pendingLocalCandidates.length) {
                        const candidate = pendingLocalCandidates.shift();
                        ws.send(JSON.stringify({ event: 'candidate', data: JSON.stringify(candidate) }));
                    }
                    return;
                }

                case 'candidate': {
                    const candidate = JSON.parse(msg.data);
                    if (!candidate) return;
                    if (!remoteDescriptionSet) {
                        pendingRemoteCandidates.push(candidate);
                        return;
                    }
                    await pc.addIceCandidate(candidate);
                }
            }
        } catch (error) {
            console.error('signalling error:', error);
        }
    };

    ws.onerror = function (evt) { console.log("ws error:", evt.data); };
}

navigator.mediaDevices.getUserMedia({
    video: { width: { max: 1280 }, height: { max: 720 }, aspectRatio: 4 / 3, frameRate: 30 },
    audio: { sampleSize: 16, channelCount: 2, echoCancellation: true }
}).then(stream => {
    document.getElementById('localVideo').srcObject = stream;
    connect(stream);
}).catch(err => {
    console.log(err);
    document.getElementById('noperm').style.display = 'block';
});
