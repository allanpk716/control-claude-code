package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"
)

// KeyManager manages signing keys with rotation support.
type KeyManager struct {
	mu         sync.RWMutex
	keys       map[string]*KeyInfo // kid -> KeyInfo
	currentKID string
	store      KeyStore
}

// NewKeyManager creates a new key manager.
// It loads existing keys from the store or generates a new key if none exist.
func NewKeyManager(store KeyStore) (*KeyManager, error) {
	km := &KeyManager{
		keys:  make(map[string]*KeyInfo),
		store: store,
	}

	// Load keys from store
	keys, err := store.LoadKeys()
	if err != nil {
		return nil, fmt.Errorf("failed to load keys: %w", err)
	}

	if len(keys) == 0 {
		// First startup: generate new key
		if err := km.generateAndStoreKey(); err != nil {
			return nil, fmt.Errorf("failed to generate initial key: %w", err)
		}
	} else {
		km.keys = keys
		currentKID, err := store.GetCurrentKeyID()
		if err != nil {
			return nil, fmt.Errorf("failed to get current key ID: %w", err)
		}
		km.currentKID = currentKID

		// If currentKID is empty but we have keys, pick the active one
		if km.currentKID == "" {
			for kid, info := range keys {
				if info.Status == "active" {
					km.currentKID = kid
					break
				}
			}
		}
	}

	return km, nil
}

// CurrentKey returns the current active signing key.
func (km *KeyManager) CurrentKey() []byte {
	km.mu.RLock()
	defer km.mu.RUnlock()

	if info, ok := km.keys[km.currentKID]; ok {
		return info.Key
	}
	return nil
}

// CurrentKeyID returns the current key ID.
func (km *KeyManager) CurrentKeyID() string {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.currentKID
}

// GetKey returns a key by ID for token validation.
// Returns an error if the key is revoked or not found.
func (km *KeyManager) GetKey(kid string) ([]byte, error) {
	km.mu.RLock()
	defer km.mu.RUnlock()

	if info, ok := km.keys[kid]; ok {
		if info.Status == "revoked" {
			return nil, fmt.Errorf("key %s has been revoked", kid)
		}
		return info.Key, nil
	}
	return nil, fmt.Errorf("key %s not found", kid)
}

// RotateKey generates a new key and marks the current key as previous.
// The old key remains valid for token validation until explicitly revoked.
func (km *KeyManager) RotateKey() error {
	km.mu.Lock()
	defer km.mu.Unlock()

	// Mark current key as previous
	if current, ok := km.keys[km.currentKID]; ok {
		current.Status = "previous"
		if err := km.store.SaveKey(current); err != nil {
			return fmt.Errorf("failed to update current key status: %w", err)
		}
	}

	// Generate new key
	newKey, err := generateSecureKey(32) // 256 bits for HS256
	if err != nil {
		return fmt.Errorf("failed to generate key: %w", err)
	}

	newKID := generateKeyID()
	newKeyInfo := &KeyInfo{
		ID:        newKID,
		Key:       newKey,
		CreatedAt: time.Now(),
		Status:    "active",
	}

	// Save to store
	if err := km.store.SaveKey(newKeyInfo); err != nil {
		return fmt.Errorf("failed to save new key: %w", err)
	}
	if err := km.store.SetCurrentKeyID(newKID); err != nil {
		return fmt.Errorf("failed to set current key ID: %w", err)
	}

	// Update memory
	km.keys[newKID] = newKeyInfo
	km.currentKID = newKID

	return nil
}

// generateAndStoreKey generates a new key and stores it.
func (km *KeyManager) generateAndStoreKey() error {
	newKey, err := generateSecureKey(32) // 256 bits for HS256
	if err != nil {
		return fmt.Errorf("failed to generate key: %w", err)
	}

	newKID := generateKeyID()
	newKeyInfo := &KeyInfo{
		ID:        newKID,
		Key:       newKey,
		CreatedAt: time.Now(),
		Status:    "active",
	}

	// Save to store
	if err := km.store.SaveKey(newKeyInfo); err != nil {
		return fmt.Errorf("failed to save key: %w", err)
	}
	if err := km.store.SetCurrentKeyID(newKID); err != nil {
		return fmt.Errorf("failed to set current key ID: %w", err)
	}

	// Update memory
	km.keys[newKID] = newKeyInfo
	km.currentKID = newKID

	return nil
}

// generateSecureKey generates a cryptographically secure random key.
func generateSecureKey(length int) ([]byte, error) {
	key := make([]byte, length)
	_, err := rand.Read(key)
	if err != nil {
		return nil, err
	}
	return key, nil
}

// generateKeyID generates a unique key ID using crypto/rand.
func generateKeyID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}
