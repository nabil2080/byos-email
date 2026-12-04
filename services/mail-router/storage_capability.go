package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type storageCapabilityClaims struct {
	V         int    `json:"v"`
	JTI       string `json:"jti"`
	Iss       string `json:"iss"`
	Aud       string `json:"aud"`
	Sub       string `json:"sub,omitempty"`
	MailboxID string `json:"mailbox_id"`
	Op        string `json:"op"`
	Prefix    string `json:"prefix"`
	Iat       int64  `json:"iat"`
	Exp       int64  `json:"exp"`
}

func isStorageCapabilityRequired() bool {
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("BYOS_ENV")), "development") {
		return true
	}
	v := strings.TrimSpace(os.Getenv("STORAGE_CAPABILITY_REQUIRED"))
	if b, err := strconv.ParseBool(v); err == nil {
		return b
	}
	return strings.EqualFold(v, "yes")
}

func loadStorageCapabilitySigningKey() (ed25519.PrivateKey, error) {
	raw := strings.TrimSpace(os.Getenv("STORAGE_CAPABILITY_SIGNING_KEY"))
	if raw == "" {
		path := strings.TrimSpace(os.Getenv("STORAGE_CAPABILITY_SIGNING_KEY_FILE"))
		if path == "" {
			path = "/run/secrets/mail_router_storage_cap_sk"
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		raw = strings.TrimSpace(string(b))
	}
	if raw == "" {
		return nil, errors.New("empty storage capability signing key")
	}
	keyBytes, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		keyBytes, err = base64.RawURLEncoding.DecodeString(raw)
		if err != nil {
			return nil, errors.New("invalid ed25519 signing key encoding")
		}
	}
	var priv ed25519.PrivateKey
	switch len(keyBytes) {
	case ed25519.SeedSize:
		if bytes.Equal(keyBytes, make([]byte, ed25519.SeedSize)) {
			return nil, errors.New("all-zero ed25519 signing seed rejected")
		}
		priv = ed25519.NewKeyFromSeed(keyBytes)
	case ed25519.PrivateKeySize:
		if bytes.Equal(keyBytes[:ed25519.SeedSize], make([]byte, ed25519.SeedSize)) {
			return nil, errors.New("all-zero ed25519 signing key rejected")
		}
		priv = ed25519.PrivateKey(keyBytes)
	default:
		return nil, errors.New("invalid ed25519 signing key length")
	}
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("invalid ed25519 public key derived from signing key")
	}
	probe := []byte("byos-storage-cap-key-check")
	if !ed25519.Verify(pub, probe, ed25519.Sign(priv, probe)) {
		return nil, errors.New("ed25519 signing keypair self-verification failed")
	}
	return priv, nil
}

func ValidateStorageCapabilityStartup() error {
	_, err := loadStorageCapabilitySigningKey()
	if err != nil {
		if isStorageCapabilityRequired() {
			return fmt.Errorf("storage capability signing key required: %w", err)
		}
		return nil
	}
	return nil
}

func mintMailRouterStorageCapability(mailboxID, prefix string) (string, error) {
	sk, err := loadStorageCapabilitySigningKey()
	if err != nil {
		return "", err
	}
	now := time.Now().Unix()
	claims := storageCapabilityClaims{
		V:         1,
		JTI:       uuid.New().String(),
		Iss:       "mail-router",
		Aud:       "storage-worker",
		Sub:       "inbound-delivery",
		MailboxID: mailboxID,
		Op:        "store",
		Prefix:    prefix,
		Iat:       now,
		Exp:       now + 60,
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadBytes)
	sig := ed25519.Sign(sk, []byte(payloadB64))
	sigB64 := base64.RawURLEncoding.EncodeToString(sig)
	return payloadB64 + "." + sigB64, nil
}
