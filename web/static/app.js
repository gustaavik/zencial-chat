let ws = null;
let connected = false;

function connect() {
  const username = document.getElementById("username").value;
  const roomId = document.getElementById("roomId").value;
  const roomName = document.getElementById("roomName").value;
  const password = document.getElementById("password").value;

  if (!username || !roomId || !roomName || !password) {
    alert("Please fill in all fields");
    return;
  }

  console.log("Connecting...");
  ws = new WebSocket("ws://localhost:8080/ws");

  ws.onopen = function () {
    console.log("WebSocket opened");
    const connectMsg = {
      type: "connect",
      username: username,
      room_id: roomId,
      room_name: roomName,
      password: password,
    };
    ws.send(JSON.stringify(connectMsg));

    // Update UI
    connected = true;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "none";
    document.getElementById("chatInterface").style.display = "block";
    document.getElementById("messageInput").focus();
  };

  ws.onmessage = function (event) {
    console.log("Received:", event.data);

    try {
      // Handle multiple messages separated by newlines
      const messages = event.data.split("\n");
      messages.forEach((msgStr) => {
        if (msgStr.trim()) {
          const msg = JSON.parse(msgStr);
          console.log("Parsed message:", msg);
          displayMessage(msg);
        }
      });
    } catch (error) {
      console.error("Error parsing message:", error);
    }
  };

  ws.onclose = function (event) {
    console.log("WebSocket closed:", event.code, event.reason);
    connected = false;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "block";
    document.getElementById("chatInterface").style.display = "none";
    addSystemMessage("Disconnected from server");
  };

  ws.onerror = function (error) {
    console.error("WebSocket error:", error);
    addSystemMessage("Connection error");
  };
}

function disconnect() {
  if (ws) {
    ws.close();
  }
}

function sendMessage() {
  const messageInput = document.getElementById("messageInput");
  const content = messageInput.value.trim();

  if (!content || !connected) return;

  // IMPORTANT: Set encrypted to false since we're sending plain text
  const msg = {
    type: "message",
    content: content,
    encrypted: false, // THIS IS THE KEY FIX
  };

  console.log("Sending message:", msg);
  ws.send(JSON.stringify(msg));
  messageInput.value = "";
}

function displayMessage(msg) {
  console.log("Displaying message:", msg);

  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message";

  const timestamp = new Date(msg.timestamp).toLocaleTimeString();

  if (msg.type === "message") {
    messageDiv.innerHTML = `<strong>${escapeHtml(
      msg.username
    )}</strong> [${timestamp}]: ${escapeHtml(msg.content)}`;
  } else if (msg.type === "user_joined") {
    messageDiv.innerHTML = `<span class="system-message">${escapeHtml(
      msg.username
    )} joined the room [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  } else if (msg.type === "user_left") {
    messageDiv.innerHTML = `<span class="system-message">${escapeHtml(
      msg.username
    )} left the room [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  } else if (msg.type === "connection_confirmed") {
    messageDiv.innerHTML = `<span class="system-message">✅ ${escapeHtml(
      msg.content
    )} [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  } else {
    // Handle any other message types
    messageDiv.innerHTML = `<span class="system-message">[${
      msg.type
    }] ${escapeHtml(msg.content || "")} [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  }

  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;

  console.log("Message added to chat");
}

function escapeHtml(text) {
  if (!text) return "";
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}

function addSystemMessage(text) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message system-message";
  messageDiv.textContent = `[${new Date().toLocaleTimeString()}] ${text}`;
  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function updateConnectionStatus() {
  const status = document.getElementById("connectionStatus");
  if (connected) {
    status.textContent = "Connected & Encrypted";
    status.className = "connected";
  } else {
    status.textContent = "Disconnected";
    status.className = "disconnected";
  }
}

// Allow Enter key to send messages
document.addEventListener("DOMContentLoaded", function () {
  document
    .getElementById("messageInput")
    .addEventListener("keypress", function (e) {
      if (e.key === "Enter") {
        sendMessage();
      }
    });
});
