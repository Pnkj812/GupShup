var msg = document.getElementById("msg");
var log = document.getElementById("log");
var slideOpen = false;
var chatWs;

function slideToggle() {
    var content = document.getElementById('chat-content');
    var icon = document.getElementById('chat-toggle-icon');
    if (slideOpen) {
        content.style.display = 'none';
        if (icon) icon.classList.remove('open');
        slideOpen = false;
    } else {
        content.style.display = 'block';
        document.getElementById('chat-alert').style.display = 'none';
        if (icon) icon.classList.add('open');
        if (msg) msg.focus();
        slideOpen = true;
    }
}

function appendLog(item) {
    var doScroll = log.scrollTop > log.scrollHeight - log.clientHeight - 1;
    log.appendChild(item);
    if (doScroll) {
        log.scrollTop = log.scrollHeight - log.clientHeight;
    }
}

function currentTime() {
    var date = new Date();
    var hour = date.getHours();
    var minute = date.getMinutes();
    if (hour < 10) hour = "0" + hour;
    if (minute < 10) minute = "0" + minute;
    return hour + ":" + minute;
}

var form = document.getElementById("form");
if (form) {
    form.onsubmit = function () {
        if (!chatWs) return false;
        if (!msg.value) return false;
        chatWs.send(msg.value);
        msg.value = "";
        return false;
    };
}

function connectChat() {
    chatWs = new WebSocket(ChatWebsocketAddr);

    chatWs.onclose = function () {
        console.log("chat websocket closed");
        setTimeout(connectChat, 1000);
    };

    chatWs.onmessage = function (evt) {
        var messages = evt.data.split('\n');
        if (!slideOpen) {
            document.getElementById('chat-alert').style.display = 'block';
        }
        for (var i = 0; i < messages.length; i++) {
            var item = document.createElement("div");
            var timeSpan = document.createElement("span");
            timeSpan.className = "chat-time";
            timeSpan.textContent = currentTime();
            item.appendChild(timeSpan);
            item.appendChild(document.createTextNode(messages[i]));
            appendLog(item);
        }
    };

    chatWs.onerror = function (evt) {
        console.log("chat error:", evt);
    };
}

connectChat();
