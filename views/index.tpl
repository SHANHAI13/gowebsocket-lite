<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.title}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: "Microsoft YaHei", sans-serif; background: #e8e8e8; }
        .chat-container { max-width: 800px; margin: 30px auto; background: #fff; border-radius: 8px; box-shadow: 0 2px 15px rgba(0,0,0,0.1); display: flex; flex-direction: column; height: 90vh; }
        .chat-header { padding: 15px 20px; background: linear-gradient(135deg, #409eff, #337ecc); color: #fff; border-radius: 8px 8px 0 0; }
        .chat-header h2 { font-size: 18px; }
        .chat-header p { font-size: 13px; opacity: 0.85; margin-top: 4px; }
        .chat-messages { flex: 1; overflow-y: auto; padding: 15px 20px; background: #fafafa; }

        .message { margin-bottom: 14px; display: flex; flex-direction: column; }
        .message.self { align-items: flex-end; }
        .message.other { align-items: flex-start; }

        .message .meta { font-size: 13px; margin-bottom: 3px; }
        .message .user { font-weight: bold; color: #409eff; }
        .message .time { color: #bbb; margin: 0 8px; font-size: 12px; }

        .message .content { padding: 9px 14px; border-radius: 6px; display: inline-block; max-width: 80%; word-break: break-word; }
        .message.other .content { background: #fff; border: 1px solid #e8e8e8; }
        .message.self .content { background: #409eff; color: #fff; }
        .message.self .user { color: #67c23a; }

        .message.system { text-align: center; align-items: center; }
        .message.system .content { background: #e6f7e6; color: #67c23a; font-size: 13px; }

        .chat-input { display: flex; padding: 15px 20px; border-top: 1px solid #eee; gap: 10px; }
        .chat-input input { flex: 1; padding: 10px 15px; border: 1px solid #ddd; border-radius: 20px; font-size: 14px; outline: none; }
        .chat-input input:focus { border-color: #409eff; }
        .chat-input button { padding: 10px 28px; background: #409eff; color: #fff; border: none; border-radius: 20px; cursor: pointer; font-size: 14px; }
        .chat-input button:hover { background: #337ecc; }
        .status { padding: 8px 20px; font-size: 12px; text-align: center; border-top: 1px solid #eee; }
        .status.connected { color: #67c23a; }
        .status.disconnected { color: #f56c6c; }
    </style>
</head>
<body>
    <div class="chat-container">
        <div class="chat-header">
            <h2>💬 WebSocket 聊天室</h2>
            <p>房间: {{.appID}} | 在线: <span id="onlineCount">0</span> 人</p>
        </div>
        <div class="chat-messages" id="messages">
            <div class="message system"><span class="content">欢迎来到聊天室~</span></div>
        </div>
        <div class="chat-input">
            <input type="text" id="msgInput" placeholder="输入消息，按回车发送..." onkeydown="if(event.keyCode===13)sendMsg()">
            <button onclick="sendMsg()">发送</button>
        </div>
        <div class="status disconnected" id="status">连接中...</div>
    </div>

    <script>
        var appID = {{.appID}};
        var wsUrl = "ws://{{.webSocketUrl}}/acc";
        var ws;
        var myName = randomName();
        var heartbeatTimer;

        function connect() {
            ws = new WebSocket(wsUrl);

            ws.onopen = function() {
                console.log("WebSocket 连接成功");
                document.getElementById("status").innerText = "已连接 | 昵称: " + myName;
                document.getElementById("status").className = "status connected";
                login();
                heartbeatTimer = setInterval(heartbeat, 30000);
            };

            ws.onmessage = function(evt) {
                console.log("收到消息:", evt.data);
                var msg = JSON.parse(evt.data);
                handleMessage(msg);
            };

            ws.onclose = function() {
                console.log("WebSocket 断开连接");
                document.getElementById("status").innerText = "连接断开，5秒后重连...";
                document.getElementById("status").className = "status disconnected";
                clearInterval(heartbeatTimer);
                setTimeout(connect, 5000);
            };

            ws.onerror = function(err) {
                console.log("WebSocket 错误:", err);
                ws.close();
            };
        }

        function login() {
            var data = { seq: genSeq(), cmd: "login", data: { userID: myName, appID: appID } };
            ws.send(JSON.stringify(data));
        }

        function heartbeat() {
            if (ws && ws.readyState === WebSocket.OPEN) {
                var data = { seq: genSeq(), cmd: "heartbeat", data: {} };
                ws.send(JSON.stringify(data));
            }
        }

        function sendMsg() {
            var input = document.getElementById("msgInput");
            var text = input.value.trim();
            if (!text) return;
            if (!ws || ws.readyState !== WebSocket.OPEN) {
                alert("连接已断开，请等待重连");
                return;
            }
            var xhr = new XMLHttpRequest();
            xhr.open("POST", "/user/sendMessageAll", true);
            xhr.setRequestHeader("Content-Type", "application/x-www-form-urlencoded");
            xhr.send("appID=" + appID + "&userID=" + myName + "&msgID=" + genSeq() + "&message=" + encodeURIComponent(text));
            addMessage("msg", myName, text, true);
            input.value = "";
        }

        function handleMessage(msg) {
            var cmd = msg.cmd;
            var resp = msg.response;
            if (!resp || resp.code !== 200) return;

            var data = resp.data;
            if (cmd === "msg" || cmd === "enter" || cmd === "exit") {
                var type = cmd === "msg" ? "msg" : "system";
                var user = data.from || "";
                var text = data.msg || data.type || "";
                addMessage(type, user, text, false);
            }
            if (cmd === "login") {
                getOnlineCount();
            }
        }

        function addMessage(type, user, text, isSelf) {
            var container = document.getElementById("messages");
            var div = document.createElement("div");
            div.className = "message " + (isSelf ? "self" : "other");
            if (type === "system") div.className = "message system";

            var now = new Date();
            var time = now.getHours().toString().padStart(2,'0') + ":" +
                       now.getMinutes().toString().padStart(2,'0') + ":" +
                       now.getSeconds().toString().padStart(2,'0');

            if (type === "system") {
                div.innerHTML = '<span class="content">' + user + " " + text + '</span>';
            } else if (isSelf) {
                div.innerHTML = '<div class="meta"><span class="time">' + time + '</span><span class="user">' + user + '</span></div>' +
                               '<span class="content">' + text + '</span>';
            } else {
                div.innerHTML = '<div class="meta"><span class="user">' + user + '</span><span class="time">' + time + '</span></div>' +
                               '<span class="content">' + text + '</span>';
            }
            container.appendChild(div);
            container.scrollTop = container.scrollHeight;
        }

        function getOnlineCount() {
            var xhr = new XMLHttpRequest();
            xhr.open("GET", "/user/list?appID=" + appID, true);
            xhr.onload = function() {
                var resp = JSON.parse(xhr.responseText);
                if (resp.code === 200 && resp.data) {
                    document.getElementById("onlineCount").innerText = resp.data.userCount || 0;
                }
            };
            xhr.send();
        }

        function genSeq() {
            return Date.now() + "-" + Math.floor(Math.random() * 1000000);
        }

        function randomName() {
            var names = ["小明", "小红", "阿花", "阿强", "小刚", "小丽", "大壮", "翠花", "铁蛋", "狗剩",
                         "赵云", "诸葛", "关羽", "张飞", "李白", "杜甫", "悟空", "八戒", "哪吒", "沉香"];
            return names[Math.floor(Math.random() * names.length)];
        }

        connect();
        getOnlineCount();
    </script>
</body>
</html>
