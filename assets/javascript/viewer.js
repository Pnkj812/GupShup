let viewerWs;
let viewerReconnectTimer;

function connectViewer() {
    const viewerCount = document.getElementById("viewer-count");
    if (!viewerCount) {
        return;
    }

    viewerWs = new WebSocket(ViewerWebsocketAddr);

    viewerWs.onclose = function () {
        console.log("websocket has closed");
        viewerCount.textContent = "0";
        clearTimeout(viewerReconnectTimer);
        viewerReconnectTimer = setTimeout(function () {
            connectViewer();
        }, 1000);
    };

    viewerWs.onmessage = function (evt) {
        const count = Number.parseInt(evt.data, 10);
        if (Number.isNaN(count)) {
            return;
        }

        viewerCount.textContent = String(count);
    };

    viewerWs.onerror = function (evt) {
        console.log("viewer websocket error", evt);
    };
}

connectViewer();
