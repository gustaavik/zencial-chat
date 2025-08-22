// Client-side end-to-end encryption using Web Crypto API
class E2EEncryption {
  constructor() {
    this.encryptionKey = null;
  }

  // Derive AES-256 key from password using PBKDF2
  async deriveKey(password, salt) {
    const encoder = new TextEncoder();
    const passwordKey = await crypto.subtle.importKey(
      "raw",
      encoder.encode(password),
      "PBKDF2",
      false,
      ["deriveKey"]
    );

    return crypto.subtle.deriveKey(
      {
        name: "PBKDF2",
        salt: salt,
        iterations: 10000,
        hash: "SHA-256",
      },
      passwordKey,
      {
        name: "AES-CBC",
        length: 256,
      },
      false,
      ["encrypt", "decrypt"]
    );
  }

  // Initialize encryption with room password
  async initializeEncryption(password) {
    // Use a fixed salt based on room password for consistency
    // In production, you might want to exchange salts between clients
    const encoder = new TextEncoder();
    const saltData = encoder.encode(password + "_salt_2025");
    const salt = await crypto.subtle
      .digest("SHA-256", saltData)
      .then((hash) => new Uint8Array(hash.slice(0, 16)));

    this.encryptionKey = await this.deriveKey(password, salt);
    return true;
  }

  // Encrypt message
  async encrypt(plaintext) {
    if (!this.encryptionKey) {
      throw new Error("Encryption not initialized");
    }

    const encoder = new TextEncoder();
    const data = encoder.encode(plaintext);

    // Generate random IV
    const iv = crypto.getRandomValues(new Uint8Array(16));

    // Encrypt
    const encrypted = await crypto.subtle.encrypt(
      {
        name: "AES-CBC",
        iv: iv,
      },
      this.encryptionKey,
      data
    );

    // Combine IV and encrypted data
    const combined = new Uint8Array(iv.length + encrypted.byteLength);
    combined.set(iv);
    combined.set(new Uint8Array(encrypted), iv.length);

    // Convert to base64
    return btoa(String.fromCharCode(...combined));
  }

  // Decrypt message
  async decrypt(ciphertext) {
    if (!this.encryptionKey) {
      throw new Error("Encryption not initialized");
    }

    try {
      // Convert from base64
      const combined = new Uint8Array(
        atob(ciphertext)
          .split("")
          .map((char) => char.charCodeAt(0))
      );

      // Extract IV and encrypted data
      const iv = combined.slice(0, 16);
      const encrypted = combined.slice(16);

      // Decrypt
      const decrypted = await crypto.subtle.decrypt(
        {
          name: "AES-CBC",
          iv: iv,
        },
        this.encryptionKey,
        encrypted
      );

      // Convert back to string
      const decoder = new TextDecoder();
      return decoder.decode(decrypted);
    } catch (error) {
      console.error("Decryption failed:", error);
      return "[Decryption Failed]";
    }
  }
}

// Global encryption instance
const e2e = new E2EEncryption();
