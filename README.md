# GupShup

<p align="center">A lightweight, open-source real-time video platform built with Go and WebRTC.</p>


<p align="center">
<a href="https://github.com/ArshTiwari2004/go-webrtc-conference/stargazers">
<img alt="GitHub Stars" src="https://img.shields.io/github/stars/ArshTiwari2004/go-webrtc-conference?style=for-the-badge&logo=github&labelColor=%23202025&color=%23205CC0">
</a>

<a href="https://github.com/ArshTiwari2004/go-webrtc-conference/network">
<img alt="GitHub Forks" src="https://img.shields.io/github/forks/ArshTiwari2004/go-webrtc-conference?style=for-the-badge&logo=github&labelColor=%23202025&color=%23205CC0">
</a>

<a href="https://github.com/ArshTiwari2004/go-webrtc-conference/releases">
<img alt="GitHub Release" src="https://img.shields.io/github/v/release/ArshTiwari2004/go-webrtc-conference?include_prereleases&style=for-the-badge&labelColor=%23202025&color=%23205CC0">
</a>
</p>

<img src="./assets/screenshots/screenshot5.png" style="width: 100%"/>


GupShup is a work-in-progress real-time video conferencing platform written in Go using Pion, WebRTC, Fiber, and WebSockets. It supports peer-to-peer video rooms, live streaming, and real-time chat with auto-reconnect and TURN relay fallback.

## Original upstream demo
<a href="https://gortc-z8va.onrender.com">
<img alt="Upstream Live Demo" src="https://img.shields.io/badge/Open-Upstream%20Demo-2ea44f?style=for-the-badge&logo=webrtc&logoColor=white&labelColor=%23202025">
</a>

## GupShup features

- **P2P Video Rooms**: Up to **8 peers per room** over direct [WebRTC](https://webrtc.org/) connections  
- **1-to-N Live Streaming**: One broadcaster with **unlimited viewers** via a dedicated stream URL  
- **Real-time Chat**: [WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API)-powered messaging inside every room and stream  
- **Live Viewer Count**: Displays active participants and updates every second  
- **Mic & Camera Controls**: Toggle audio or video without leaving the room  
- **One-Click Invite**: Instantly copy and share the room link  
- **Auto-Reconnect**: [WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API) and peer connections recover automatically on drops  
- **100% free and open source** under the [MIT License](https://opensource.org/licenses/MIT)

### Planned features (with code scaffold):
- **Screen sharing**: `getDisplayMedia` API, minimal server change needed
- **Room passcode**: SHA-256 the passcode into the room UUID derivation
- **Recording**: MediaRecorder API on client, upload to S3 or local disk

The Go server is **signaling-only**: it never sees your video or audio. Media flows peer-to-peer (or via TURN in hard NAT cases). Take a look at the [NAT traversal](https://webrtc.org/getting-started/turn-server) with STUN and TURN server configs.

<p align="center">
  <img src="https://readme-typing-svg.herokuapp.com?color=4FFFB0&size=24&center=true&vCenter=true&width=600&lines=Start+a+video+call+in+seconds;No+installs;No+accounts;Just+a+link">
</p>

<p align="center">
  <img src="assets/demo/demo.gif" width="900">
</p>

## Compiling from Source
- Install `go (>=1.20)`, `git` and `nodejs`
- Open this project: `cd /Users/pankajsingh/Documents/Playground/GupShup`
- run `go mod tidy` : install all the dependencies `fiber`, `pion`, `webRTC` and `webSocket`
- install air: `go install github.com/air-verse/air@latest` or check the installation here [`air-verse/air`](https://github.com/air-verse/air).
The project already includes an `air.toml` configuration file.
- run the project with hot reload: `air`
- for prod requirement, configure turn server and create TURN credentials using a provider like [metered.ca](https://www.metered.ca/tools/openrelay/) and then update the `turnConfig` in `pkg/webrtc/peers.go`
- update the ICE server configuration in: `assets/js/peer.js` and `assets/js/stream.js`
- run the server: `go run ./cmd`; the server starts at `http://localhost:8080`
- create or join a room: `http://localhost:8080/room/<room-id>` and share the room link with another user to for a call.

GupShup uses a TURN relay server to allow video/audio streams when direct peer-to-peer connections fail due to NAT or firewalls.

## Spin up with ![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat&logo=docker&logoColor=white)
- GupShup includes a `Makefile` and Docker setup for easier development
- build the development images: `make build-dev`
- start services: `make run-dev`
- view the logs: `make logs-dev`
- stop docker containers: `make clean-dev`
- the Makefile internally uses: `containers/composes/dc.dev.yml` to start all required services

## Persistence

Currently, GupShup is stateless by design, rooms live in memory and expire when the server restarts.
Future versions will introduce ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-336791?style=flat&logo=postgresql&logoColor=white) and ![Redis](https://img.shields.io/badge/Redis-DC382D?style=flat&logo=redis&logoColor=white) for persistent rooms, user accounts, chat history, and horizontal scaling.

## <a name="issues">Issues </a>

if my code sucks feel free to [open an issue](https://github.com/ArshTiwari2004/go-webrtc-conference/issues/new) and let me know!

<img src="https://media1.giphy.com/media/v1.Y2lkPTc5MGI3NjExdXF4OHY5ZDQydmF2NjloajN4MDZoeWJ6NGE1dmJnZzVhb2RhdTdkcyZlcD12MV9pbnRlcm5hbF9naWZfYnlfaWQmY3Q9Zw/Y1ybQjHgteZLa/giphy.webp" height="65" alt="GIF">

This project is based on [Arsh Tiwari's go-webrtc-conference](https://github.com/ArshTiwari2004/go-webrtc-conference). Please preserve the original MIT license and attribution when redistributing it.

## Contributing
Contributions are welcome! Feel free to fork the repo, create a branch, and submit a pull request.

## License
Distributed under the MIT License.  
![License](https://img.shields.io/github/license/ArshTiwari2004/go-webrtc-conference)
See the [LICENSE](./LICENSE) file for more information.

find me on: 
<p align="left">
  <a href="https://www.linkedin.com/in/arsh-tiwari-072609284/" target="_blank">
    <img src="https://cdn-icons-png.flaticon.com/512/174/174857.png" width="28" alt="LinkedIn">
  </a>
  &nbsp;&nbsp;
  <a href="https://x.com/ArshTiwari17" target="_blank">
    <img src="https://cdn-icons-png.flaticon.com/512/5968/5968830.png" width="28" alt="Twitter X">
  </a>
  &nbsp;&nbsp;
  <a href="https://github.com/ArshTiwari2004" target="_blank">
    <img src="https://cdn-icons-png.flaticon.com/512/733/733553.png" width="28" alt="GitHub">
  </a>
  &nbsp;&nbsp;
  <a href="https://arsh-portfolio-delta.vercel.app/" target="_blank">
    <img src="https://cdn-icons-png.flaticon.com/512/1006/1006771.png" width="28" alt="Portfolio">
  </a>
  &nbsp;&nbsp;
  <a href="https://www.youtube.com/@TeamSynapse3" target="_blank">
    <img src="https://cdn-icons-png.flaticon.com/512/1384/1384060.png" width="28" alt="YouTube">
  </a>
</p>


