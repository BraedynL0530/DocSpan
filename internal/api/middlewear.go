package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
)

func (s *Server) GenApiKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}

	rawKey := hex.EncodeToString(key)
	hash := sha256.Sum256([]byte(rawKey))
	hashedHex := hex.EncodeToString(hash[:])

	_, err := s.Db.ExecContext(
		context.Background(),
		"INSERT INTO api_keys (key_hash, tier, active) VALUES (?, ?, ?)",
		hashedHex,
		"tier1",
		true,
	)
	if err != nil {
		return "", err
	}

	return rawKey, nil
}

func (s *Server) VerifyApiKey(key string) (bool, string, error) {
	var tier string
	hashKey := sha256.Sum256([]byte(key))
	hashedHex := hex.EncodeToString(hashKey[:])

	err := s.Db.QueryRowContext(context.Background(), //or r.Context() if i change to http reqeuest
		"SELECT tier FROM api_keys WHERE key_hash = ? AND active = true",
		hashedHex,
	).Scan(&tier)

	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return true, tier, nil
}

//TODO: a way to upgrade api key
