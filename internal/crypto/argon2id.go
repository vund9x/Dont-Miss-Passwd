package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	TimeCost   uint32
	MemoryCost uint32
	Threads    uint8
	KeyLength  uint32
	SaltLength uint32
}

func (p *Params) MemoryCostMB() uint32 {
	if p == nil {
		return 64
	}
	return p.MemoryCost / 1024
}

var DefaultParams = Params{
	TimeCost:   2,
	MemoryCost: 64 * 1024,
	Threads:    2,
	KeyLength:  16,
	SaltLength: 16,
}

var ErrPepperRequired = errors.New("pepper is required for deterministic mode")

func EncodeHint(hint string, deterministic bool, pepper string, params *Params) (string, error) {
	if params == nil {
		params = &DefaultParams
	}

	var salt []byte
	var err error
	if deterministic {
		if pepper == "" {
			return "", ErrPepperRequired
		}
		salt = deterministicSalt(hint, pepper, params.SaltLength)
	} else {
		salt, err = randomSalt(params.SaltLength)
		if err != nil {
			return "", err
		}
	}

	hashInput := buildHashInput(hint, pepper)
	hash := argon2.IDKey([]byte(hashInput), salt, params.TimeCost, params.MemoryCost, params.Threads, params.KeyLength)

	saltBase64 := base64.RawStdEncoding.EncodeToString(salt)
	hashBase64 := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", params.MemoryCost, params.TimeCost, params.Threads, saltBase64, hashBase64)
	return encoded, nil
}

func randomSalt(saltLength uint32) ([]byte, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generate salt: %w", err)
	}
	return salt, nil
}

func deterministicSalt(hint string, pepper string, saltLength uint32) []byte {
	sum := sha256.Sum256([]byte("salt|" + pepper + "|" + hint))
	salt := make([]byte, saltLength)
	if int(saltLength) > len(sum) {
		for i := range salt {
			salt[i] = sum[i%len(sum)]
		}
	} else {
		copy(salt, sum[:saltLength])
	}
	return salt
}

func buildHashInput(hint string, pepper string) string {
	if pepper == "" {
		return hint
	}
	return "input|" + pepper + "|" + hint
}
