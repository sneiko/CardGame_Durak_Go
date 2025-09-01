package tgutils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TelegramUser — строгая структура пользователя из Telegram
type TelegramUser struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name,omitempty"`
	Username     string `json:"username,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
	PhotoURL     string `json:"photo_url,omitempty"`
	IsPremium    bool   `json:"is_premium,omitempty"`
	AllowsWrite  bool   `json:"allows_write_to_pm,omitempty"`
}

// AuthResult — результат успешной аутентификации
type AuthResult struct {
	User         *TelegramUser
	AuthDate     time.Time
	ChatType     string
	ChatInstance string
}

// ValidateAuthData проверяет initData от Telegram и возвращает данные пользователя
func ValidateAuthData(inputData string, botToken string, maxAge time.Duration) (*AuthResult, error) {
	params, err := parseInitData(inputData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse init data: %w", err)
	}

	telegramHash, ok := params["hash"]
	if !ok {
		return nil, fmt.Errorf("hash not found in init data")
	}
	delete(params, "hash")
	delete(params, "sign_raw")

	// Сортируем ключи по алфавиту
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var dataCheckList []string
	for _, k := range keys {
		dataCheckList = append(dataCheckList, fmt.Sprintf("%s=%s", k, params[k]))
	}
	dataCheckString := strings.Join(dataCheckList, "\n")

	secretKey := sha256.Sum256([]byte(botToken))

	mac := hmac.New(sha256.New, secretKey[:])
	mac.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expectedHash), []byte(telegramHash)) {
		return nil, fmt.Errorf("invalid hash: data is not authentic")
	}

	authDateStr := params["auth_date"]
	authDateUnix, err := strconv.ParseInt(authDateStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid auth_date: %s", authDateStr)
	}
	authDate := time.Unix(authDateUnix, 0)

	// Проверяем актуальность (защита от replay-атак)
	if maxAge > 0 {
		if time.Since(authDate) > maxAge {
			return nil, fmt.Errorf("auth_date is too old: %v", authDate)
		}
	}

	var user *TelegramUser
	if userStr, ok := params["user"]; ok {
		userJSON, err := url.QueryUnescape(userStr)
		if err != nil {
			return nil, fmt.Errorf("failed to unescape user data: %w", err)
		}

		user = &TelegramUser{}
		if err := json.Unmarshal([]byte(userJSON), user); err != nil {
			return nil, fmt.Errorf("failed to parse user JSON: %w, raw: %s", err, userJSON)
		}
	} else {
		return nil, fmt.Errorf("user data not found in init data")
	}

	return &AuthResult{
		User:         user,
		AuthDate:     authDate,
		ChatType:     params["chat_type"],
		ChatInstance: params["chat_instance"],
	}, nil
}

// parseInitData — парсит строку вида "key=value&key2=value" в map
func parseInitData(inputData string) (map[string]string, error) {
	inputData = strings.ReplaceAll(inputData, "%20", "+")
	params, err := url.ParseQuery(inputData)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for k, v := range params {
		if len(v) > 0 {
			result[k] = v[0] // берём первое значение
		}
	}
	return result, nil
}
