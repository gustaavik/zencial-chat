let ws = null;
let connected = false;
let currentRoomId = null;
let currentUsername = null;
let keyExchangeComplete = false;
let connectedUsers = new Set();
let manualDisconnect = false;
let retryCount = 0;
const maxRetries = 3;

// Determine WebSocket URL based on current protocol
function getWebSocketURL() {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const host = window.location.host;
  return `${protocol}//${host}/ws`;
}

// Check if we're in a secure context
function isSecureContext() {
  return (
    window.location.protocol === "https:" ||
    window.location.hostname === "localhost"
  );
}

// Initialize encryption on page load
document.addEventListener("DOMContentLoaded", async function () {
  // Reset connection state on page load
  manualDisconnect = false;
  retryCount = 0;
  connected = false;

  // Check secure context for Safari
  if (!isSecureContext()) {
    addSystemMessage("⚠️ For best compatibility with Safari, use HTTPS");
  }

  try {
    // Check for Web Crypto API support
    if (!window.crypto || !window.crypto.subtle) {
      console.error("Web Crypto API not supported");
      addSystemMessage(
        "❌ Your browser doesn't support the required encryption features"
      );
      return;
    }

    // Check if crypto is available in this context
    if (!window.isSecureContext && window.location.protocol !== "https:") {
      addSystemMessage("⚠️ Crypto features may be limited in insecure context");
    }

    await signalEncryption.initialize();
    console.log("🔐 Signal-like encryption ready");

    // Test basic crypto functionality
    try {
      const testKey = await crypto.subtle.generateKey(
        {
          name: "AES-GCM",
          length: 256,
        },
        false,
        ["encrypt", "decrypt"]
      );
      console.log("✅ Crypto functionality test passed");
      addSystemMessage("🔐 Encryption initialized successfully");
    } catch (error) {
      console.error("❌ Crypto functionality test failed:", error);
      addSystemMessage("⚠️ Encryption may not work properly - try using HTTPS");
    }
  } catch (error) {
    console.error("Failed to initialize encryption:", error);
    addSystemMessage("❌ Failed to initialize encryption: " + error.message);
  }

  // Setup event listeners
  document
    .getElementById("messageInput")
    .addEventListener("keypress", function (e) {
      if (e.key === "Enter") {
        sendMessage();
      }
    });

  // Handle page unload to disconnect cleanly
  window.addEventListener("beforeunload", function () {
    if (ws && ws.readyState === WebSocket.OPEN) {
      manualDisconnect = true;
      ws.close(1000, "Page unload");
    }
  });

  // Display connection info
  const wsURL = getWebSocketURL();
  console.log("WebSocket URL:", wsURL);
  addSystemMessage(`🔗 WebSocket will connect to: ${wsURL}`);
});

async function connect() {
  const username = document.getElementById("username").value;
  const roomId = document.getElementById("roomId").value;
  const roomName = document.getElementById("roomName").value;
  const password = document.getElementById("password").value;

  if (!username || !roomId || !roomName || !password) {
    alert("Please fill in all fields");
    return;
  }

  currentUsername = username;
  currentRoomId = roomId;

  // Reset connection state
  manualDisconnect = false;
  retryCount = 0;

  const wsURL = getWebSocketURL();
  console.log("Connecting to:", wsURL);

  async function attemptConnection() {
    try {
      ws = new WebSocket(wsURL);

      ws.onopen = async function () {
        console.log("✅ WebSocket connected successfully to", wsURL);
        addSystemMessage("✅ Connected to secure WebSocket");

        // Get our public key bundle for sharing
        let publicKeyBundle;
        try {
          publicKeyBundle = await signalEncryption.getPublicKeyBundle();
          console.log("🔑 Generated public key bundle:", publicKeyBundle);
        } catch (error) {
          console.error("❌ Failed to generate public key bundle:", error);
          addSystemMessage(
            "⚠️ Encryption key generation failed - using insecure mode"
          );
          publicKeyBundle = null;
        }

        const connectMsg = {
          type: "connect",
          username: username,
          room_id: roomId,
          room_name: roomName,
          password: password,
          publicKeyBundle: publicKeyBundle,
        };

        console.log("📤 Sending connect message:", connectMsg);

        try {
          ws.send(JSON.stringify(connectMsg));
          console.log("✅ Connect message sent successfully");
          addSystemMessage("🔑 Connecting with end-to-end encryption...");
        } catch (error) {
          console.error("❌ Failed to send connect message:", error);
          addSystemMessage("❌ Failed to send connection request");
        }
      };

      ws.onmessage = function (event) {
        console.log("📥 Raw message received:", event.data);

        const messages = event.data.split("\n");
        messages.forEach((msgStr) => {
          if (msgStr.trim()) {
            try {
              const parsedMsg = JSON.parse(msgStr);
              console.log("📋 Parsed message:", parsedMsg);
              handleMessage(parsedMsg);
            } catch (error) {
              console.error("❌ Failed to parse message:", msgStr, error);
            }
          }
        });
      };

      ws.onclose = function (event) {
        console.log(
          "WebSocket closed:",
          event.code,
          event.reason,
          "Manual:",
          manualDisconnect
        );
        connected = false;
        keyExchangeComplete = false;
        connectedUsers.clear();
        updateConnectionStatus();
        document.getElementById("connectForm").style.display = "block";
        document.getElementById("chatInterface").style.display = "none";

        // Handle different close codes
        if (event.code === 1006) {
          addSystemMessage("❌ Connection lost unexpectedly");
        } else if (event.code === 1015) {
          addSystemMessage("❌ TLS handshake failed - check certificate");
        }

        // Only retry if it wasn't a manual disconnect and we haven't hit retry limit
        if (
          !manualDisconnect &&
          event.code !== 1000 &&
          retryCount < maxRetries
        ) {
          retryCount++;
          addSystemMessage(
            `🔄 Connection lost, retrying... (${retryCount}/${maxRetries})`
          );
          setTimeout(attemptConnection, 2000 * retryCount);
        } else if (!manualDisconnect && retryCount >= maxRetries) {
          addSystemMessage("❌ Failed to connect after multiple attempts");
          if (window.location.protocol === "http:") {
            addSystemMessage(
              "💡 Try using HTTPS for better Safari compatibility"
            );
          }
        } else if (manualDisconnect) {
          addSystemMessage("✅ Disconnected successfully");
          manualDisconnect = false;
          retryCount = 0;
        }
      };

      ws.onerror = function (error) {
        console.error("WebSocket error:", error);
        addSystemMessage("❌ Connection error occurred");

        // Safari-specific error handling
        if (window.location.protocol === "http:") {
          addSystemMessage("💡 Safari works better with HTTPS connections");
        }
      };

      // Update UI
      connected = true;
      updateConnectionStatus();
      document.getElementById("connectForm").style.display = "none";
      document.getElementById("chatInterface").style.display = "block";
      document.getElementById("messageInput").focus();
    } catch (error) {
      console.error("Failed to create WebSocket:", error);
      addSystemMessage("❌ Failed to create WebSocket connection");

      if (retryCount < maxRetries) {
        retryCount++;
        addSystemMessage(
          `🔄 Connection failed, retrying... (${retryCount}/${maxRetries})`
        );
        setTimeout(attemptConnection, 2000 * retryCount);
      }
    }
  }

  attemptConnection();
}

async function handleMessage(msg) {
  switch (msg.type) {
    case "connection_confirmed":
      handleConnectionConfirmed(msg);
      break;

    case "message":
      await handleChatMessage(msg);
      break;

    case "user_joined":
      handleUserJoined(msg);
      break;

    case "user_left":
      handleUserLeft(msg);
      break;

    case "public_key_bundle":
      handlePublicKeyBundle(msg);
      break;

    case "key_exchange_request":
      await handleKeyExchangeRequest(msg);
      break;

    case "key_exchange_response":
      await handleKeyExchangeResponse(msg);
      break;

    case "key_exchange_complete":
      handleKeyExchangeComplete(msg);
      break;

    case "error":
      handleServerError(msg);
      break;

    default:
      console.log("Unknown message type:", msg.type);
  }
}

function handleConnectionConfirmed(msg) {
  console.log("✅ Connection confirmed by server");
  addSystemMessage("✅ Successfully joined the room");

  // Update UI to show we're connected
  connected = true;
  updateConnectionStatus();
}

function handleServerError(msg) {
  console.error("Server error:", msg.error);
  addSystemMessage("❌ Server error: " + msg.error);

  // If it's a connection error, show connect form again
  if (msg.error.includes("connection") || msg.error.includes("parse")) {
    connected = false;
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "block";
    document.getElementById("chatInterface").style.display = "none";
  }
}

async function handleChatMessage(msg) {
  if (msg.encrypted && msg.encryptedContent) {
    // This is a Signal-encrypted message
    try {
      const decryptedContent = await signalEncryption.decryptMessage(
        msg.username,
        msg.encryptedContent
      );
      displayMessage({
        ...msg,
        content: decryptedContent,
        encrypted: true,
      });
    } catch (error) {
      console.error("Failed to decrypt message:", error);
      displayMessage({
        ...msg,
        content: "[🔒 Decryption Failed]",
        encrypted: true,
      });
    }
  } else {
    // Regular message
    displayMessage(msg);
  }
}

function handleUserJoined(msg) {
  connectedUsers.add(msg.username);
  displayMessage(msg);
  updateUsersList();

  console.log(`📥 User ${msg.username} joined the room`);
}

function handlePublicKeyBundle(msg) {
  console.log(`📥 Received public key bundle from ${msg.username}`);

  // If this is not us and we have their public key bundle, initiate key exchange
  if (msg.username !== currentUsername && msg.senderPublicKeyBundle) {
    console.log(`🔄 Initiating key exchange with ${msg.username}`);
    setTimeout(
      () => initiateKeyExchange(msg.username, msg.senderPublicKeyBundle),
      1000
    );
  }
}

function handleUserLeft(msg) {
  connectedUsers.delete(msg.username);
  displayMessage(msg);

  // Clean up session
  signalEncryption.resetSession(msg.username);
  updateUsersList();
}

async function initiateKeyExchange(username, publicKeyBundle) {
  try {
    addSystemMessage(`🔄 Starting key exchange with ${username}...`);

    // Perform X3DH as initiator
    const result = await signalEncryption.performX3DH(
      username,
      publicKeyBundle,
      true
    );

    // Send our ephemeral key to the other user
    const keyExchangeMsg = {
      type: "key_exchange_request",
      targetUser: username,
      ephemeralKey: result.ephemeralKey,
      senderPublicKeyBundle: await signalEncryption.getPublicKeyBundle(),
    };

    ws.send(JSON.stringify(keyExchangeMsg));
  } catch (error) {
    console.error("Key exchange initiation failed:", error);
    addSystemMessage(`❌ Key exchange with ${username} failed`);
  }
}

async function handleKeyExchangeRequest(msg) {
  if (msg.targetUser !== currentUsername) return;

  try {
    addSystemMessage(`🔄 Completing key exchange with ${msg.username}...`);

    // Complete X3DH as responder
    const bundleWithEphemeral = {
      ...msg.senderPublicKeyBundle,
      ephemeralKey: msg.ephemeralKey,
    };

    await signalEncryption.performX3DH(
      msg.username,
      bundleWithEphemeral,
      false
    );

    // Send confirmation
    const responseMsg = {
      type: "key_exchange_response",
      targetUser: msg.username,
      success: true,
    };

    ws.send(JSON.stringify(responseMsg));

    addSystemMessage(`✅ Secure channel established with ${msg.username}`);
  } catch (error) {
    console.error("Key exchange response failed:", error);

    const responseMsg = {
      type: "key_exchange_response",
      targetUser: msg.username,
      success: false,
    };

    ws.send(JSON.stringify(responseMsg));
  }
}

async function handleKeyExchangeResponse(msg) {
  if (msg.targetUser !== currentUsername) return;

  if (msg.success) {
    addSystemMessage(`✅ Secure channel established with ${msg.username}`);

    // Notify completion
    const completeMsg = {
      type: "key_exchange_complete",
      targetUser: msg.username,
    };

    ws.send(JSON.stringify(completeMsg));

    keyExchangeComplete = true;
    updateConnectionStatus();
  } else {
    addSystemMessage(`❌ Key exchange with ${msg.username} failed`);
  }
}

function handleKeyExchangeComplete(msg) {
  if (msg.targetUser !== currentUsername) return;
  keyExchangeComplete = true;
  updateConnectionStatus();
}

function disconnect() {
  if (ws) {
    console.log("Manual disconnect initiated");
    manualDisconnect = true;
    connected = false;

    // Close with normal closure code
    ws.close(1000, "Manual disconnect");

    // Reset UI immediately
    keyExchangeComplete = false;
    connectedUsers.clear();
    updateConnectionStatus();
    document.getElementById("connectForm").style.display = "block";
    document.getElementById("chatInterface").style.display = "none";

    addSystemMessage("🔌 Disconnected manually");
  }
}

async function sendMessage() {
  const messageInput = document.getElementById("messageInput");
  const content = messageInput.value.trim();

  if (!content || !connected) return;

  // Try to send encrypted message to all connected users
  let encryptedForAny = false;
  const encryptedMessages = new Map();

  for (const username of connectedUsers) {
    if (username === currentUsername) continue;

    const sessionInfo = signalEncryption.getSessionInfo(username);
    if (sessionInfo && sessionInfo.hasSession) {
      try {
        const encryptedContent = await signalEncryption.encryptMessage(
          username,
          content
        );
        encryptedMessages.set(username, encryptedContent);
        encryptedForAny = true;
      } catch (error) {
        console.error(`Failed to encrypt for ${username}:`, error);
      }
    }
  }

  if (encryptedForAny) {
    // Send Signal-encrypted message
    const msg = {
      type: "signal_message",
      content: content, // Plain content for our own display
      encryptedMessages: Object.fromEntries(encryptedMessages),
      encrypted: true,
    };

    ws.send(JSON.stringify(msg));

    // Display in our chat immediately
    displayMessage({
      type: "message",
      content: content,
      username: currentUsername,
      timestamp: new Date(),
      encrypted: true,
      fromSelf: true,
    });
  } else {
    // Fallback to regular message if no encrypted sessions
    const msg = {
      type: "message",
      content: content,
      encrypted: false,
    };

    ws.send(JSON.stringify(msg));
    addSystemMessage("⚠️ Message sent without encryption (no secure sessions)");
  }

  messageInput.value = "";
}

function displayMessage(msg) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message";

  const timestamp = new Date(msg.timestamp).toLocaleTimeString();

  if (msg.type === "message" || msg.type === "signal_message") {
    const encryptionIcon = msg.encrypted ? "🔒" : "🔓";
    const selfClass = msg.fromSelf ? " self-message" : "";

    messageDiv.innerHTML = `
      <div class="message-header">
        <strong>${msg.username}</strong> 
        <span class="encryption-indicator">${encryptionIcon}</span>
        <span class="timestamp">[${timestamp}]</span>
      </div>
      <div class="message-content">${msg.content}</div>
    `;
    messageDiv.className += selfClass;
  } else if (msg.type === "user_joined") {
    messageDiv.innerHTML = `<span class="system-message">🟢 ${msg.username} joined the room [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  } else if (msg.type === "user_left") {
    messageDiv.innerHTML = `<span class="system-message">🔴 ${msg.username} left the room [${timestamp}]</span>`;
    messageDiv.className += " system-message";
  }

  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function addSystemMessage(text) {
  const chatBox = document.getElementById("chatBox");
  const messageDiv = document.createElement("div");
  messageDiv.className = "message system-message";
  messageDiv.innerHTML = `<span class="system-message">ℹ️ ${text}</span>`;
  chatBox.appendChild(messageDiv);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function updateConnectionStatus() {
  const status = document.getElementById("connectionStatus");
  const protocol = window.location.protocol === "https:" ? "HTTPS" : "HTTP";

  if (connected) {
    if (keyExchangeComplete || connectedUsers.size <= 1) {
      status.textContent = `🔐 Connected via ${protocol} & End-to-End Encrypted`;
      status.className = "connected encrypted";
    } else {
      status.textContent = `🔄 Connected via ${protocol} - Establishing Encryption...`;
      status.className = "connected establishing";
    }
  } else {
    status.textContent = "🔴 Disconnected";
    status.className = "disconnected";
  }
}

function updateUsersList() {
  const usersList = document.getElementById("usersList");
  if (!usersList) {
    // Create users list if it doesn't exist
    const usersContainer = document.createElement("div");
    usersContainer.id = "usersContainer";
    usersContainer.innerHTML = `
      <h3>Connected Users</h3>
      <div id="usersList"></div>
    `;
    document.querySelector(".container").appendChild(usersContainer);
  }

  const list = document.getElementById("usersList");
  list.innerHTML = "";

  connectedUsers.forEach((username) => {
    const userDiv = document.createElement("div");
    userDiv.className = "user-item";

    const sessionInfo = signalEncryption.getSessionInfo(username);
    const encryptionStatus = sessionInfo?.hasSession ? "🔒" : "🔓";

    userDiv.innerHTML = `
      <span class="username">${username}</span>
      <span class="encryption-status">${encryptionStatus}</span>
    `;

    list.appendChild(userDiv);
  });
}
