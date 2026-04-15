package handler

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"dont-miss-passwd/internal/crypto"
)

type pageData struct {
	Title          string
	Hint           string
	Encoded        string
	Hash           string
	Error          string
	Deterministic  bool
	PepperSet      bool
	UsingEnvPepper bool
	Params         *crypto.Params
	ShowAdvanced   bool
}

type webHandler struct {
	tmpl   *template.Template
	pepper string
}

func NewWebHandler(pepper string) http.Handler {
	tmpl := template.Must(template.ParseFiles("web/templates/index.tmpl"))
	return &webHandler{tmpl: tmpl, pepper: pepper}
}

func (h *webHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		hasEnvPepper := h.pepper != ""
		h.render(w, pageData{
			Title:          "What is my Passwd?",
			PepperSet:      hasEnvPepper,
			UsingEnvPepper: hasEnvPepper,
			Params:         &crypto.DefaultParams,
		})
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			h.render(w, pageData{
				Title:     "What is my Passwd?",
				Error:     "Không thể đọc dữ liệu gửi lên. Vui lòng thử lại.",
				PepperSet: h.pepper != "",
				Params:    &crypto.DefaultParams,
			})
			return
		}

		hint := strings.TrimSpace(r.FormValue("hint"))
		deterministic := r.FormValue("deterministic") == "on"
		inputPepper := strings.TrimSpace(r.FormValue("master_key"))
		showAdvanced := r.FormValue("show_advanced") == "on"

		effectivePepper := inputPepper
		usingEnvPepper := false
		if effectivePepper == "" {
			effectivePepper = h.pepper
			usingEnvPepper = effectivePepper != ""
		}

		params := crypto.DefaultParams
		if showAdvanced {
			if tc := parseUint32(r.FormValue("timeCost")); tc > 0 {
				params.TimeCost = tc
			}
			if mcMB := parseUint32(r.FormValue("memoryCostMB")); mcMB > 0 {
				params.MemoryCost = mcMB * 1024
			}
			if th := parseUint8(r.FormValue("threads")); th > 0 {
				params.Threads = th
			}
			if kl := parseUint32(r.FormValue("keyLength")); kl > 0 {
				params.KeyLength = kl
			}
			if sl := parseUint32(r.FormValue("saltLength")); sl > 0 {
				params.SaltLength = sl
			}
		}

		if hint == "" {
			h.render(w, pageData{
				Title:          "What is my Passwd?",
				Error:          "Vui lòng nhập từ gợi nhớ trước khi tạo mã.",
				Deterministic:  deterministic,
				PepperSet:      effectivePepper != "",
				UsingEnvPepper: usingEnvPepper,
				Params:         &params,
				ShowAdvanced:   showAdvanced,
			})
			return
		}

		encoded, err := crypto.EncodeHint(hint, deterministic, effectivePepper, &params)
		if err != nil {
			errorMessage := "Có lỗi xảy ra khi tạo mã hóa Argon2id."
			if errors.Is(err, crypto.ErrPepperRequired) {
				errorMessage = "Thiếu master key bí mật. Hãy nhập tại form hoặc cấu hình APP_MASTER_PEPPER trước khi dùng chế độ chuỗi cố định."
			}

			h.render(w, pageData{
				Title:          "What is my Passwd?",
				Hint:           hint,
				Error:          errorMessage,
				Deterministic:  deterministic,
				PepperSet:      effectivePepper != "",
				UsingEnvPepper: usingEnvPepper,
				Params:         &params,
				ShowAdvanced:   showAdvanced,
			})
			return
		}

		var hash string
		parts := strings.Split(encoded, "$")
		if len(parts) > 0 {
			hash = parts[len(parts)-1]
		}

		h.render(w, pageData{
			Title:          "What is my Passwd?",
			Hint:           hint,
			Encoded:        encoded,
			Hash:           hash,
			Deterministic:  deterministic,
			PepperSet:      effectivePepper != "",
			UsingEnvPepper: usingEnvPepper,
			Params:         &params,
			ShowAdvanced:   showAdvanced,
		})
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *webHandler) render(w http.ResponseWriter, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func parseUint32(s string) uint32 {
	v, _ := strconv.ParseUint(s, 10, 32)
	return uint32(v)
}

func parseUint8(s string) uint8 {
	v, _ := strconv.ParseUint(s, 10, 8)
	return uint8(v)
}
