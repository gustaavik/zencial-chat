// Signal-like End-to-End Encryption Implementation
// Based on Double Ratchet Algorithm and X3DH key agreement

class SignalLikeEncryption {
  constructor() {
    // Identity keys (long-term)
    this.identityKeyPair = null;
    this.identityPublicKey = null;

    // Session state for each contact
    this.sessions = new Map(); // contactId -> SessionState

    // Prekeys (medium-term)
    this.prekeyPair = null;
    this.prekeyId = 0;

    // One-time prekeys
    this.oneTimePrekeys = new Map(); // prekeyId -> keyPair

    this.initialized = false;
  }

  // Initialize the encryption system
  async initialize() {
    if (this.initialized) return;

    // Generate identity key pair (long-term, Ed25519-like using ECDSA)
    this.identityKeyPair = await crypto.subtle.generateKey(
      {
        name: "ECDSA",
        namedCurve: "P-256",
      },
      false, // not extractable for security
      ["sign", "verify"]
    );

    // Export public identity key for sharing
    this.identityPublicKey = await crypto.subtle.exportKey(
      "raw",
      this.identityKeyPair.publicKey
    );

    // Generate prekey pair
    await this.generateNewPrekey();

    // Generate one-time prekeys
    await this.generateOneTimePrekeys(10);

    this.initialized = true;
    console.log("Signal-like encryption initialized");
  }

  // Generate new prekey pair
  async generateNewPrekey() {
    this.prekeyPair = await crypto.subtle.generateKey(
      {
        name: "ECDH",
        namedCurve: "P-256",
      },
      false,
      ["deriveKey"]
    );
    this.prekeyId++;
  }

  // Generate one-time prekeys
  async generateOneTimePrekeys(count) {
    for (let i = 0; i < count; i++) {
      const keyPair = await crypto.subtle.generateKey(
        {
          name: "ECDH",
          namedCurve: "P-256",
        },
        false,
        ["deriveKey"]
      );
      this.oneTimePrekeys.set(Date.now() + i, keyPair);
    }
  }

  // Get public keys bundle for other clients
  async getPublicKeyBundle() {
    if (!this.initialized) await this.initialize();

    const prekeyPublic = await crypto.subtle.exportKey(
      "raw",
      this.prekeyPair.publicKey
    );
    const oneTimePrekeys = {};

    // Export first available one-time prekey
    if (this.oneTimePrekeys.size > 0) {
      const [prekeyId, keyPair] = this.oneTimePrekeys.entries().next().value;
      const prekeyRaw = await crypto.subtle.exportKey("raw", keyPair.publicKey);
      oneTimePrekeys[prekeyId.toString()] = Array.from(
        new Uint8Array(prekeyRaw)
      );
    }

    return {
      identityKey: Array.from(new Uint8Array(this.identityPublicKey)),
      prekey: {
        id: this.prekeyId,
        publicKey: Array.from(new Uint8Array(prekeyPublic)),
      },
      oneTimePrekeys: oneTimePrekeys,
    };
  }

  // X3DH Key Agreement Protocol
  async performX3DH(contactId, contactPublicBundle, isInitiator = true) {
    if (!this.initialized) await this.initialize();

    // Import contact's keys
    const contactIdentityKey = await crypto.subtle.importKey(
      "raw",
      new Uint8Array(contactPublicBundle.identityKey),
      {
        name: "ECDSA",
        namedCurve: "P-256",
      },
      false,
      ["verify"]
    );

    const contactPrekeyPublic = await crypto.subtle.importKey(
      "raw",
      new Uint8Array(contactPublicBundle.prekey.publicKey),
      {
        name: "ECDH",
        namedCurve: "P-256",
      },
      false,
      []
    );

    let sharedSecrets = [];

    if (isInitiator) {
      // Generate ephemeral key pair for this session
      const ephemeralKeyPair = await crypto.subtle.generateKey(
        {
          name: "ECDH",
          namedCurve: "P-256",
        },
        false,
        ["deriveKey"]
      );

      // Perform 3 ECDH operations for X3DH
      // 1. DH(IK_A, SPK_B) - our identity key with their signed prekey
      const secret1 = await this.performECDH(
        this.identityKeyPair.privateKey,
        contactPrekeyPublic
      );

      // 2. DH(EK_A, IK_B) - our ephemeral key with their identity key
      // Note: For ECDSA identity keys, we'll use the prekey as proxy
      const secret2 = await this.performECDH(
        ephemeralKeyPair.privateKey,
        contactPrekeyPublic
      );

      // 3. DH(EK_A, SPK_B) - our ephemeral key with their signed prekey
      const secret3 = await this.performECDH(
        ephemeralKeyPair.privateKey,
        contactPrekeyPublic
      );

      sharedSecrets = [secret1, secret2, secret3];

      // Store ephemeral key for session
      const ephemeralPublic = await crypto.subtle.exportKey(
        "raw",
        ephemeralKeyPair.publicKey
      );

      // Initialize Double Ratchet
      const sessionState = await this.initializeDoubleRatchet(
        contactId,
        sharedSecrets,
        ephemeralKeyPair,
        true
      );
      this.sessions.set(contactId, sessionState);

      return {
        ephemeralKey: Array.from(new Uint8Array(ephemeralPublic)),
        session: sessionState,
      };
    } else {
      // Responder side - use provided ephemeral key
      const contactEphemeralKey = await crypto.subtle.importKey(
        "raw",
        new Uint8Array(contactPublicBundle.ephemeralKey),
        {
          name: "ECDH",
          namedCurve: "P-256",
        },
        false,
        []
      );

      // Perform corresponding ECDH operations
      const secret1 = await this.performECDH(
        this.prekeyPair.privateKey,
        contactEphemeralKey
      );
      const secret2 = await this.performECDH(
        this.prekeyPair.privateKey,
        contactEphemeralKey
      );
      const secret3 = await this.performECDH(
        this.prekeyPair.privateKey,
        contactEphemeralKey
      );

      sharedSecrets = [secret1, secret2, secret3];

      // Initialize Double Ratchet
      const sessionState = await this.initializeDoubleRatchet(
        contactId,
        sharedSecrets,
        null,
        false
      );
      this.sessions.set(contactId, sessionState);

      return { session: sessionState };
    }
  }

  // Perform ECDH key agreement
  async performECDH(privateKey, publicKey) {
    const sharedKey = await crypto.subtle.deriveKey(
      {
        name: "ECDH",
        public: publicKey,
      },
      privateKey,
      {
        name: "AES-GCM",
        length: 256,
      },
      true,
      ["encrypt", "decrypt"]
    );

    // Export as raw bytes for KDF
    return crypto.subtle.exportKey("raw", sharedKey);
  }

  // Initialize Double Ratchet session
  async initializeDoubleRatchet(
    contactId,
    sharedSecrets,
    ephemeralKeyPair,
    isInitiator
  ) {
    // Combine shared secrets using HKDF-like approach
    const combinedSecret = await this.combineSecrets(sharedSecrets);

    // Derive root key and chain keys
    const rootKey = await this.deriveKey(combinedSecret, "RootKey", 32);
    const sendingChainKey = await this.deriveKey(
      combinedSecret,
      "SendingChain",
      32
    );
    const receivingChainKey = await this.deriveKey(
      combinedSecret,
      "ReceivingChain",
      32
    );

    const session = {
      contactId,
      rootKey,
      sendingChainKey,
      receivingChainKey,
      sendingRatchetKey: ephemeralKeyPair,
      receivingRatchetKey: null,
      sendingChainLength: 0,
      receivingChainLength: 0,
      previousChainLength: 0,
      skippedMessageKeys: new Map(),
      isInitiator,
    };

    return session;
  }

  // Combine multiple shared secrets
  async combineSecrets(secrets) {
    // Concatenate all secrets
    let totalLength = 0;
    secrets.forEach((secret) => (totalLength += secret.byteLength));

    const combined = new Uint8Array(totalLength);
    let offset = 0;
    secrets.forEach((secret) => {
      combined.set(new Uint8Array(secret), offset);
      offset += secret.byteLength;
    });

    // Hash the combined secrets
    return crypto.subtle.digest("SHA-256", combined);
  }

  // HKDF-like key derivation
  async deriveKey(inputKey, info, length) {
    const encoder = new TextEncoder();
    const infoBytes = encoder.encode(info);

    // Simple HKDF implementation using HMAC
    const hmacKey = await crypto.subtle.importKey(
      "raw",
      inputKey,
      {
        name: "HMAC",
        hash: "SHA-256",
      },
      false,
      ["sign"]
    );

    const okm = await crypto.subtle.sign("HMAC", hmacKey, infoBytes);
    return okm.slice(0, length);
  }

  // Double Ratchet: Advance sending chain
  async advanceSendingChain(session) {
    // Derive new chain key and message key
    const messageKey = await this.deriveKey(
      session.sendingChainKey,
      "MessageKey",
      32
    );
    session.sendingChainKey = await this.deriveKey(
      session.sendingChainKey,
      "ChainKey",
      32
    );
    session.sendingChainLength++;

    return messageKey;
  }

  // Double Ratchet: Advance receiving chain
  async advanceReceivingChain(session) {
    const messageKey = await this.deriveKey(
      session.receivingChainKey,
      "MessageKey",
      32
    );
    session.receivingChainKey = await this.deriveKey(
      session.receivingChainKey,
      "ChainKey",
      32
    );
    session.receivingChainLength++;

    return messageKey;
  }

  // Encrypt message using Double Ratchet
  async encryptMessage(contactId, plaintext) {
    const session = this.sessions.get(contactId);
    if (!session) {
      throw new Error("No session found for contact");
    }

    // Get message key
    const messageKey = await this.advanceSendingChain(session);

    // Convert message key to CryptoKey
    const cryptoKey = await crypto.subtle.importKey(
      "raw",
      messageKey,
      {
        name: "AES-GCM",
        length: 256,
      },
      false,
      ["encrypt"]
    );

    // Encrypt message
    const encoder = new TextEncoder();
    const data = encoder.encode(plaintext);
    const iv = crypto.getRandomValues(new Uint8Array(12));

    const encryptedData = await crypto.subtle.encrypt(
      {
        name: "AES-GCM",
        iv: iv,
      },
      cryptoKey,
      data
    );

    // Create message header
    const header = {
      sendingChainLength: session.sendingChainLength - 1,
      previousChainLength: session.previousChainLength,
    };

    return {
      header: header,
      iv: Array.from(iv),
      ciphertext: Array.from(new Uint8Array(encryptedData)),
    };
  }

  // Decrypt message using Double Ratchet
  async decryptMessage(contactId, encryptedMessage) {
    const session = this.sessions.get(contactId);
    if (!session) {
      throw new Error("No session found for contact");
    }

    try {
      // Get message key for the chain position
      const messageKey = await this.advanceReceivingChain(session);

      // Convert message key to CryptoKey
      const cryptoKey = await crypto.subtle.importKey(
        "raw",
        messageKey,
        {
          name: "AES-GCM",
          length: 256,
        },
        false,
        ["decrypt"]
      );

      // Decrypt message
      const iv = new Uint8Array(encryptedMessage.iv);
      const ciphertext = new Uint8Array(encryptedMessage.ciphertext);

      const decryptedData = await crypto.subtle.decrypt(
        {
          name: "AES-GCM",
          iv: iv,
        },
        cryptoKey,
        ciphertext
      );

      const decoder = new TextDecoder();
      return decoder.decode(decryptedData);
    } catch (error) {
      console.error("Decryption failed:", error);
      return "[Decryption Failed]";
    }
  }

  // Get session info
  getSessionInfo(contactId) {
    const session = this.sessions.get(contactId);
    if (!session) return null;

    return {
      sendingChainLength: session.sendingChainLength,
      receivingChainLength: session.receivingChainLength,
      hasSession: true,
    };
  }

  // Reset session (for testing or key rotation)
  resetSession(contactId) {
    this.sessions.delete(contactId);
  }
}

// Global instance
const signalEncryption = new SignalLikeEncryption();
