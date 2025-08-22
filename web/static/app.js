let ws = null;
let connected = false;
let connectionAttempts = 0;

function connect() {
  const username = document.getElementById("username").value;
  const roomId = document.getElementById("roomId").value;
  const roomName = document.getElementById("roomName").value;
  const password = document.getElementById("password").value;

  if (!username || !roomId || !roomName || !password) {
    alert("Please fill in all fields");
    return;
  }

  connectionAttempts++;
  console.log(`Connection attempt #${connectionAttempts}`);
  console.log("Connecting with:", { username, roomId, roomName });

  ws = new WebSocket("ws://localhost:8080/ws");

  ws.onopen = function () {
    console.log("WebSocket connection opened");
    const connectMsg = {
      type: "connect",
      username: username,
      room_id: roomId,
      room_name: roomName,
      password: password,
    };
    console.log("Sending connect message:", connectMsg);
    ws.send(JSON.stringify(connectMsg));

    // Update UI immediately
    connected = true;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "none";
    document.getElementById("chatInterface").style.display = "block";
    document.getElementById("messageInput").focus();

    addSystemMessage("Connected to server, waiting for room confirmation...");
  };

  ws.onmessage = function (event) {
    console.log("Raw message received:", event.data);

    try {
      const messages = event.data.split("\n");
      messages.forEach((msgStr) => {
        if (msgStr.trim()) {
          console.log("Processing message:", msgStr);
          const msg = JSON.parse(msgStr);
          displayMessage(msg);
        }
      });
    } catch (error) {
      console.error("Error processing message:", error);
      addSystemMessage("Error processing message from server");
    }
  };

  ws.onclose = function (event) {
    console.log("WebSocket connection closed:", event);
    console.log("Close code:", event.code);
    console.log("Close reason:", event.reason);
    console.log("Was clean:", event.wasClean);

    connected = false;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "block";
    document.getElementById("chatInterface").style.display = "none";

    if (event.code === 1006) {
      addSystemMessage("Connection lost unexpectedly (code 1006)");
    } else {
      addSystemMessage(
        `Connection closed (code: ${event.code}, reason: ${event.reason})`
      );
    }
  };

  ws.onerror = function (error) {
    console.error("WebSocket error:", error);
    addSystemMessage("WebSocket error occurred - check console for details");
  };

  // Set up a timeout to detect if connection hangs
  setTimeout(() => {
    if (ws.readyState === WebSocket.CONNECTING) {
      console.warn("Connection taking longer than expected");
      addSystemMessage("Connection taking longer than expected...");
    }
  }, 5000);
}

function disconnect() {
  console.log("Manual disconnect requested");
  if (ws) {
    ws.close(1000, "User requested disconnect");
  }
}

function sendMessage() {
  const messageInput = document.getElementById("messageInput");
  const content = messageInput.value.trim();

  if (!content) {
    console.log("Empty message, not sending");
    return;
  }

  if (!connected || !ws || ws.readyState !== WebSocket.OPEN) {
    console.log("Cannot send message - not connected");
    addSystemMessage("Cannot send message - not connected");
    return;
  }

  const msg = {
    type: "message",
    content: content,
    encrypted: true,
  };

  console.log("Sending message:", msg);

  try {
    ws.send(JSON.stringify(msg));
    messageInput.value = "";
    console.log("Message sent successfully");
  } catch (error) {
    console.error("Error sending message:", error);
    addSystemMessage("Error sending message");
  }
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
  } else {
    console.log("Unknown message type:", msg.type);
    messageDiv.innerHTML = `<span class="system-message">Unknown message type: ${msg.type} [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  }

  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function escapeHtml(text) {
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}

function addSystemMessage(text) {
  console.log("System message:", text);

  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message system-message";
  messageDiv.textContent = `[${new Date().toLocaleTimeString()}] ${text}`;
  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function updateConnectionStatus() {
  const status = document.getElementById("connectionStatus");
  if (connected && ws && ws.readyState === WebSocket.OPEN) {
    status.textContent = "Connected & Encrypted";
    status.className = "connected";
  } else {
    status.textContent = "Disconnected";
    status.className = "disconnected";
  }
}

// Periodically check connection status
setInterval(() => {
  if (ws) {
    console.log("WebSocket readyState:", ws.readyState);
    if (connected && ws.readyState !== WebSocket.OPEN) {
      console.log("Connection state mismatch detected");
      connected = false;
      updateConnectionStatus();
    }
  }
}, 5000);

// Allow Enter key to send messages
document.addEventListener("DOMContentLoaded", function () {
  console.log("DOM loaded");

  document
    .getElementById("messageInput")
    .addEventListener("keypress", function (e) {
      if (e.key === "Enter") {
        sendMessage();
      }
    });

  // Log any unhandled errors
  window.addEventListener("error", function (e) {
    console.error("Unhandled error:", e.error);
    addSystemMessage(`JavaScript error: ${e.message}`);
  });
});
