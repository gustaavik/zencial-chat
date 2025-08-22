// Client-side hybrid encryption using RSA + AES
class HybridEncryption {
  constructor() {
    this.keyPair = null;
    this.publicKeyPem = null;
    this.userPublicKeys = new Map(); // username -> public key
  }

  // Generate RSA key pair
  async generateKeyPair() {
    try {
      this.keyPair = await crypto.subtle.generateKey(
        {
          name: "RSA-OAEP",
          modulusLength: 2048,
          publicExponent: new Uint8Array([1, 0, 1]),
          hash: "SHA-256",
        },
        true,
        ["encrypt", "decrypt"]
      );

      // Export public key to PEM format
      this.publicKeyPem = await this.exportPublicKeyToPem(
        this.keyPair.publicKey
      );
      return true;
    } catch (error) {
      console.error("Failed to generate key pair:", error);
      return false;
    }
  }

  // Export public key to PEM format
  async exportPublicKeyToPem(publicKey) {
    const exported = await crypto.subtle.exportKey("spki", publicKey);
    const exportedAsString = String.fromCharCode.apply(
      null,
      new Uint8Array(exported)
    );
    const exportedAsBase64 = btoa(exportedAsString);
    const pemExported = `-----BEGIN PUBLIC KEY-----\n${exportedAsBase64
      .match(/.{1,64}/g)
      .join("\n")}\n-----END PUBLIC KEY-----`;
    return pemExported;
  }

  // Import public key from PEM format
  async importPublicKeyFromPem(pemString) {
    try {
      const pemHeader = "-----BEGIN PUBLIC KEY-----";
      const pemFooter = "-----END PUBLIC KEY-----";
      const pemContents = pemString
        .replace(pemHeader, "")
        .replace(pemFooter, "")
        .replace(/\s/g, "");
      const binaryDerString = atob(pemContents);
      const binaryDer = new Uint8Array(binaryDerString.length);
      for (let i = 0; i < binaryDerString.length; i++) {
        binaryDer[i] = binaryDerString.charCodeAt(i);
      }

      return await crypto.subtle.importKey(
        "spki",
        binaryDer.buffer,
        {
          name: "RSA-OAEP",
          hash: "SHA-256",
        },
        false,
        ["encrypt"]
      );
    } catch (error) {
      console.error("Failed to import public key:", error);
      return null;
    }
  }

  // Store a user's public key
  async addUserPublicKey(username, pemPublicKey) {
    const publicKey = await this.importPublicKeyFromPem(pemPublicKey);
    if (publicKey) {
      this.userPublicKeys.set(username, publicKey);
      console.log(`Added public key for user: ${username}`);
    }
  }

  // Generate random AES key
  async generateAESKey() {
    return await crypto.subtle.generateKey(
      {
        name: "AES-CBC",
        length: 256,
      },
      true,
      ["encrypt", "decrypt"]
    );
  }

  // Encrypt data with AES
  async encryptWithAES(data, aesKey) {
    const encoder = new TextEncoder();
    const dataBuffer = encoder.encode(data);
    const iv = crypto.getRandomValues(new Uint8Array(16));

    const encrypted = await crypto.subtle.encrypt(
      {
        name: "AES-CBC",
        iv: iv,
      },
      aesKey,
      dataBuffer
    );

    // Combine IV and encrypted data
    const combined = new Uint8Array(iv.length + encrypted.byteLength);
    combined.set(iv);
    combined.set(new Uint8Array(encrypted), iv.length);

    return btoa(String.fromCharCode(...combined));
  }

  // Decrypt data with AES
  async decryptWithAES(encryptedData, aesKey) {
    try {
      const combined = new Uint8Array(
        atob(encryptedData)
          .split("")
          .map((char) => char.charCodeAt(0))
      );

      const iv = combined.slice(0, 16);
      const encrypted = combined.slice(16);

      const decrypted = await crypto.subtle.decrypt(
        {
          name: "AES-CBC",
          iv: iv,
        },
        aesKey,
        encrypted
      );

      const decoder = new TextDecoder();
      return decoder.decode(decrypted);
    } catch (error) {
      console.error("AES decryption failed:", error);
      return "[Decryption Failed]";
    }
  }

  // Encrypt AES key with RSA public key
  async encryptAESKeyWithRSA(aesKey, publicKey) {
    const exported = await crypto.subtle.exportKey("raw", aesKey);
    const encrypted = await crypto.subtle.encrypt(
      {
        name: "RSA-OAEP",
      },
      publicKey,
      exported
    );
    return btoa(String.fromCharCode(...new Uint8Array(encrypted)));
  }

  // Decrypt AES key with RSA private key
  async decryptAESKeyWithRSA(encryptedKey) {
    try {
      const encryptedBuffer = new Uint8Array(
        atob(encryptedKey)
          .split("")
          .map((char) => char.charCodeAt(0))
      );

      const decrypted = await crypto.subtle.decrypt(
        {
          name: "RSA-OAEP",
        },
        this.keyPair.privateKey,
        encryptedBuffer
      );

      return await crypto.subtle.importKey(
        "raw",
        decrypted,
        {
          name: "AES-CBC",
          length: 256,
        },
        false,
        ["encrypt", "decrypt"]
      );
    } catch (error) {
      console.error("Failed to decrypt AES key:", error);
      return null;
    }
  }

  // Encrypt message for all users in the room
  async encryptMessage(plaintext, currentUser) {
    if (!this.keyPair) {
      throw new Error("Key pair not generated");
    }

    // Generate random AES key for this message
    const aesKey = await this.generateAESKey();

    // Encrypt the message with AES
    const encryptedContent = await this.encryptWithAES(plaintext, aesKey);

    // Encrypt the AES key for each user (including self)
    const encryptedKeys = {};

    // Add self
    encryptedKeys[currentUser] = await this.encryptAESKeyWithRSA(
      aesKey,
      this.keyPair.publicKey
    );

    // Add other users
    for (const [username, publicKey] of this.userPublicKeys) {
      if (username !== currentUser) {
        encryptedKeys[username] = await this.encryptAESKeyWithRSA(
          aesKey,
          publicKey
        );
      }
    }

    return {
      content: encryptedContent,
      encryptedKeys: encryptedKeys,
    };
  }

  // Decrypt message using own private key
  async decryptMessage(encryptedContent, encryptedKeys, username) {
    if (!this.keyPair) {
      throw new Error("Key pair not generated");
    }

    if (!encryptedKeys[username]) {
      console.error("No encrypted key found for current user");
      return "[No Key Available]";
    }

    // Decrypt the AES key
    const aesKey = await this.decryptAESKeyWithRSA(encryptedKeys[username]);
    if (!aesKey) {
      return "[Key Decryption Failed]";
    }

    // Decrypt the message content
    return await this.decryptWithAES(encryptedContent, aesKey);
  }

  // Get public key in PEM format
  getPublicKeyPem() {
    return this.publicKeyPem;
  }

  // Check if encryption is ready
  isReady() {
    return this.keyPair !== null && this.publicKeyPem !== null;
  }
}

// Global encryption instance
const hybridCrypto = new HybridEncryption();
