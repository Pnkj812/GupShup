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

    const remoteMedia = new Map();

    function playWhenAllowed(element) {
        const attempt = function () {
            element.play().then(function () {
                document.removeEventListener('pointerdown', attempt);
                document.removeEventListener('keydown', attempt);
            }).catch(function () {
                // Browsers can block remote audio until the first interaction.
            });
        };
        attempt();
        document.addEventListener('pointerdown', attempt);
        document.addEventListener('keydown', attempt);
    }

    function removeRemoteMedia(streamID) {
        const remote = remoteMedia.get(streamID);
        if (!remote) return;
        if (remote.video && remote.video.parentNode) remote.video.parentNode.remove();
        if (remote.audio && remote.audio.parentNode) remote.audio.parentNode.remove();
        remoteMedia.delete(streamID);
        if (document.querySelectorAll('#videos .peer').length <= 1) {
            document.getElementById('noone').style.display = 'flex';
        }
    }

    pc.ontrack = function (event) {
        const sourceStream = event.streams[0];
        const streamID = sourceStream ? sourceStream.id : event.track.id;
        let remote = remoteMedia.get(streamID);
        if (!remote) {
            remote = {};
            remoteMedia.set(streamID, remote);
        }

        if (event.track.kind === 'audio') {
            if (!remote.audio) {
                const audio = document.createElement('audio');
                audio.autoplay = true;
                audio.srcObject = new MediaStream([event.track]);
                document.body.appendChild(audio);
                remote.audio = audio;
                playWhenAllowed(audio);
            }
        } else if (!remote.video) {
            const col = document.createElement('div');
            col.className = 'peer';

            const video = document.createElement('video');
            video.srcObject = new MediaStream([event.track]);
            video.autoplay = true;
            video.playsInline = true;
            video.muted = true;
            col.appendChild(video);

            const label = document.createElement('div');
            label.className = 'peer-label';
            label.textContent = 'Peer';
            col.appendChild(label);

            document.getElementById('noone').style.display = 'none';
            document.getElementById('nocon').style.display = 'none';
            document.getElementById('videos').appendChild(col);
            remote.video = col;
            playWhenAllowed(video);
        }

        event.track.addEventListener('ended', function () {
            if (!sourceStream || sourceStream.getTracks().every(track => track.readyState === 'ended')) {
                removeRemoteMedia(streamID);
            }
        });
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

    pc.onconnectionstatechange = function () {
        console.log('peer connection state:', pc.connectionState);
        if (pc.connectionState === 'connected') {
            document.getElementById('nocon').style.display = 'none';
        }
    };

    pc.onicecandidateerror = function (event) {
        console.warn('ICE candidate error:', event.errorCode, event.errorText);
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
