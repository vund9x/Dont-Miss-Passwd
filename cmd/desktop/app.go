package main

import (
	"context"
	"strings"

	"dont-miss-passwd/internal/crypto"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type EncodeResult struct {
	Hash    string `json:"hash"`
	Encoded string `json:"encoded"`
	Error   string `json:"error,omitempty"`
}

type Argon2Params struct {
	TimeCost   uint32 `json:"timeCost"`
	MemoryCost uint32 `json:"memoryCost"`
	Threads    uint8  `json:"threads"`
	KeyLength  uint32 `json:"keyLength"`
	SaltLength uint32 `json:"saltLength"`
}

// GenerateArgon2id handles the argon2id string generation
func (a *App) GenerateArgon2id(hint string, deterministic bool, pepper string, pArg *Argon2Params) EncodeResult {
	if hint == "" {
		return EncodeResult{Error: "Vui lòng nhập từ gợi nhớ trước khi tạo mã."}
	}
	
	params := crypto.DefaultParams
	if pArg != nil {
		if pArg.TimeCost > 0 { params.TimeCost = pArg.TimeCost }
		if pArg.MemoryCost > 0 { params.MemoryCost = pArg.MemoryCost * 1024 } // if frontend sends MB
		if pArg.Threads > 0 { params.Threads = pArg.Threads }
		if pArg.KeyLength > 0 { params.KeyLength = pArg.KeyLength }
		if pArg.SaltLength > 0 { params.SaltLength = pArg.SaltLength }
	}

	encoded, err := crypto.EncodeHint(hint, deterministic, pepper, &params)
	if err != nil {
		errorMessage := "Có lỗi xảy ra khi tạo mã hóa Argon2id."
		if err.Error() == crypto.ErrPepperRequired.Error() || strings.Contains(err.Error(), "master key/pepper is required") {
			errorMessage = "Thiếu master key bí mật. Hãy nhập cấu hình trước khi dùng chế độ chuỗi cố định."
		}
		return EncodeResult{Error: errorMessage}
	}

	var hash string
	parts := strings.Split(encoded, "$")
	if len(parts) > 0 {
		hash = parts[len(parts)-1]
	}

	return EncodeResult{
		Hash:    hash,
		Encoded: encoded,
	}
}
