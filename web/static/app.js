let ws = null;
let connected = false;
let currentUsername = "";

// Initialize encryption when page loads
document.addEventListener("DOMContentLoaded", async function () {
  console.log("Generating RSA key pair...");
  const success = await hybridCrypto.generateKeyPair();
  if (success) {
    console.log("Key pair generated successfully");
    document.getElementById("keyStatus").textContent = "Keys Generated ✓";
    document.getElementById("keyStatus").className = "key-ready";
  } else {
    console.error("Failed to generate key pair");
    document.getElementById("keyStatus").textContent =
      "Key Generation Failed ✗";
    document.getElementById("keyStatus").className = "key-error";
  }

  // Set up event listeners
  document
    .getElementById("messageInput")
    .addEventListener("keypress", function (e) {
      if (e.key === "Enter") {
        sendMessage();
      }
    });
});

async function connect() {
  const username = document.getElementById("username").value;
  const roomId = document.getElementById("roomId").value;
  const roomName = document.getElementById("roomName").value;

  if (!username || !roomId || !roomName) {
    alert("Please fill in all fields");
    return;
  }

  if (!hybridCrypto.isReady()) {
    alert("Encryption keys not ready. Please wait and try again.");
    return;
  }

  currentUsername = username;
  ws = new WebSocket("ws://localhost:8080/ws");

  ws.onopen = function () {
    const connectMsg = {
      type: "connect",
      username: username,
      room_id: roomId,
      room_name: roomName,
      public_key: hybridCrypto.getPublicKeyPem(),
    };
    ws.send(JSON.stringify(connectMsg));
  };

  ws.onmessage = function (event) {
    const messages = event.data.split("\n");
    messages.forEach((msgStr) => {
      if (msgStr.trim()) {
        const msg = JSON.parse(msgStr);
        handleMessage(msg);
      }
    });
  };

  ws.onclose = function () {
    connected = false;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "block";
    document.getElementById("chatInterface").style.display = "none";
  };

  ws.onerror = function (error) {
    console.error("WebSocket error:", error);
    addSystemMessage("Connection error occurred");
  };

  // Update UI
  connected = true;
  updateConnectionStatus();
  document.getElementById("connectForm").style.display = "none";
  document.getElementById("chatInterface").style.display = "block";
  document.getElementById("messageInput").focus();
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
    // Encrypt message for all users in the room
    const encrypted = await hybridCrypto.encryptMessage(
      content,
      currentUsername
    );

    const msg = {
      type: "message",
      content: encrypted.content,
      encrypted: true,
      encrypted_keys: encrypted.encryptedKeys,
    };

    ws.send(JSON.stringify(msg));
    messageInput.value = "";
  } catch (error) {
    console.error("Failed to encrypt message:", error);
    addSystemMessage("Failed to encrypt message");
  }
}

async function handleMessage(msg) {
  if (msg.type === "key_exchange") {
    // Handle public key exchange
    try {
      const keyExchangeData = JSON.parse(msg.content);
      await hybridCrypto.addUserPublicKey(
        keyExchangeData.username,
        keyExchangeData.public_key
      );
      addSystemMessage(
        `🔑 Received public key from ${keyExchangeData.username}`
      );
    } catch (error) {
      console.error("Failed to handle key exchange:", error);
    }
  } else if (msg.type === "message") {
    await displayMessage(msg);
  } else if (msg.type === "user_joined") {
    addSystemMessage(
      `${msg.username} joined the room [${formatTimestamp(msg.timestamp)}]`
    );
  } else if (msg.type === "user_left") {
    addSystemMessage(
      `${msg.username} left the room [${formatTimestamp(msg.timestamp)}]`
    );
    // Remove their public key
    hybridCrypto.userPublicKeys.delete(msg.username);
  }
}

async function displayMessage(msg) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message";

  const timestamp = formatTimestamp(msg.timestamp);
  let content = msg.content;

  // Decrypt message if it's encrypted
  if (msg.encrypted && msg.encrypted_keys) {
    try {
      content = await hybridCrypto.decryptMessage(
        msg.content,
        msg.encrypted_keys,
        currentUsername
      );
    } catch (error) {
      console.error("Failed to decrypt message:", error);
      content = "[Decryption Failed]";
    }
  }

  // Check if this is our own message
  const isOwnMessage = msg.username === currentUsername;
  if (isOwnMessage) {
    messageDiv.className += " own-message";
  }

  messageDiv.innerHTML = `<strong>${msg.username}</strong> [${timestamp}]: ${content}`;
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
    status.textContent = "Connected & Encrypted (RSA + AES)";
    status.className = "connected";
  } else {
    status.textContent = "Disconnected";
    status.className = "disconnected";
  }
}

function formatTimestamp(timestamp) {
  return new Date(timestamp).toLocaleTimeString();
}
