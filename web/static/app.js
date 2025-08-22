let ws = null;
let connected = false;
let currentUsername = "";

async function connect() {
  const username = document.getElementById("username").value;
  const roomId = document.getElementById("roomId").value;
  const roomName = document.getElementById("roomName").value;
  const password = document.getElementById("password").value;

  if (!username || !roomId || !roomName || !password) {
    alert("Please fill in all fields");
    return;
  }

  try {
    // Initialize end-to-end encryption with the room password
    addSystemMessage("🔐 Initializing encryption...");
    await e2e.initializeEncryption(password);
    addSystemMessage("✅ Encryption initialized successfully");

    currentUsername = username;

    ws = new WebSocket("ws://localhost:8080/ws");

    ws.onopen = function () {
      const connectMsg = {
        type: "connect",
        username: username,
        room_id: roomId,
        room_name: roomName,
        password: password,
      };
      ws.send(JSON.stringify(connectMsg));
    };

    ws.onmessage = async function (event) {
      const messages = event.data.split("\n");
      for (const msgStr of messages) {
        if (msgStr.trim()) {
          const msg = JSON.parse(msgStr);
          await displayMessage(msg);
        }
      }
    };

    ws.onclose = function () {
      connected = false;
      updateConnectionStatus();
      document.getElementById("connectForm").style.display = "block";
      document.getElementById("chatInterface").style.display = "none";
      addSystemMessage("❌ Disconnected from server");
    };

    ws.onerror = function (error) {
      console.error("WebSocket error:", error);
      addSystemMessage("❌ Connection error occurred");
    };

    // Update UI
    connected = true;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "none";
    document.getElementById("chatInterface").style.display = "block";

    // Focus message input
    document.getElementById("messageInput").focus();
    addSystemMessage("🔗 Connected to secure chat room");
  } catch (error) {
    console.error("Encryption initialization failed:", error);
    alert("Failed to initialize encryption. Please try again.");
  }
}

function disconnect() {
  if (ws) {
    ws.close();
  }
}

async function sendMessage() {
  const messageInput = document.getElementById("messageInput");
  const content = messageInput.value.trim();

  if (!content || !connected) return;

  try {
    // Encrypt the message on the client side
    const encryptedContent = await e2e.encrypt(content);

    const msg = {
      type: "message",
      content: encryptedContent,
      encrypted: true,
    };

    ws.send(JSON.stringify(msg));

    // Display our own message immediately (decrypted)
    displayOwnMessage(content);

    messageInput.value = "";
  } catch (error) {
    console.error("Failed to encrypt message:", error);
    addSystemMessage("❌ Failed to encrypt message");
  }
}

async function displayMessage(msg) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message";

  const timestamp = new Date(msg.timestamp).toLocaleTimeString();

  if (msg.type === "message") {
    // Skip our own messages since we display them immediately
    if (msg.username === currentUsername) {
      return;
    }

    let displayContent = msg.content;

    // Decrypt message if it's encrypted
    if (msg.encrypted) {
      try {
        displayContent = await e2e.decrypt(msg.content);
      } catch (error) {
        console.error("Failed to decrypt message:", error);
        displayContent = "[🔒 Encrypted Message - Decryption Failed]";
      }
    }

    messageDiv.innerHTML = `<strong>${escapeHtml(
      msg.username
    )}</strong> [${timestamp}]: ${escapeHtml(displayContent)}`;
  } else if (msg.type === "user_joined") {
    messageDiv.innerHTML = `<span class="system-message">👋 ${escapeHtml(
      msg.username
    )} joined the room [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  } else if (msg.type === "user_left") {
    messageDiv.innerHTML = `<span class="system-message">👋 ${escapeHtml(
      msg.username
    )} left the room [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  }

  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function displayOwnMessage(content) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message own-message";

  const timestamp = new Date().toLocaleTimeString();
  messageDiv.innerHTML = `<strong>${escapeHtml(
    currentUsername
  )}</strong> [${timestamp}]: ${escapeHtml(content)}`;

  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function addSystemMessage(text) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message system-message";
  messageDiv.textContent = text;
  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function updateConnectionStatus() {
  const status = document.getElementById("connectionStatus");
  if (connected) {
    status.textContent = "🔐 Connected & End-to-End Encrypted";
    status.className = "connected";
  } else {
    status.textContent = "❌ Disconnected";
    status.className = "disconnected";
  }
}

function escapeHtml(text) {
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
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
