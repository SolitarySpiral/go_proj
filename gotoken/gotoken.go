package gotoken

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// VKAuthResponse — структура ответа от oauth.vk.com
type VKAuthResponse struct {
	AccessToken   string `json:"access_token"`
	UserID        int    `json:"user_id"`
	ValidationSid string `json:"validation_sid"`
	Error         string `json:"error"`
	ErrorDesc     string `json:"error_description"`
}

// VKTokenGetter — аналог твоего класса
type VKTokenGetter struct {
	Session    *http.Client
	Config     map[string]string
	ConfigFile string
}

// NewVKTokenGetter — создаёт экземпляр
func NewVKTokenGetter() *VKTokenGetter {
	return &VKTokenGetter{
		Session:    &http.Client{},
		ConfigFile: "./gotoken/config.json",
		Config:     make(map[string]string),
	}
}

// loadConfig загружает конфиг из файла
func (v *VKTokenGetter) LoadConfig() {
	data, err := os.ReadFile(v.ConfigFile)
	if err != nil {
		return // файла нет — ок
	}
	json.Unmarshal(data, &v.Config)
}

// saveConfig сохраняет конфиг
func (v *VKTokenGetter) saveConfig() {
	data, _ := json.MarshalIndent(v.Config, "", "  ")
	os.WriteFile(v.ConfigFile, data, 0600)
}

// loadSecret загружает секрет из конфига или из stdin
func (v *VKTokenGetter) loadSecret(key, prompt string) string {
	if val, ok := v.Config[key]; ok && val != "" {
		return val
	}
	fmt.Print(prompt)
	var val string
	fmt.Scanln(&val)
	v.Config[key] = val
	v.saveConfig()
	return val
}

// auth выполняет запрос к oauth.vk.com
func (v *VKTokenGetter) auth(login, password string, twoFA bool, code string) (*VKAuthResponse, error) {
	params := url.Values{}
	params.Set("grant_type", "password")
	params.Set("client_id", "6146827")
	params.Set("client_secret", "qVxWRF1CwHERuIrKBnqe")
	params.Set("scope", "user,groups,wall,photos,video,chanels")
	params.Set("username", login)
	params.Set("password", password)
	params.Set("v", "5.275")
	params.Set("2fa_supported", "1")
	if twoFA {
		params.Set("force_sms", "1")
		if code != "" {
			params.Set("code", code)
		}
	} else {
		params.Set("force_sms", "0")
	}

	resp, err := v.Session.PostForm("https://oauth.vk.com/token", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var authResp VKAuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return nil, err
	}
	return &authResp, nil
}

// GetToken возвращает токен (основная логика)
func (v *VKTokenGetter) GetToken() string {
	v.LoadConfig()

	login := v.loadSecret("login", "Введите логин: ")
	password := v.loadSecret("password", "Введите пароль: ")

	resp, err := v.auth(login, password, false, "")
	if err != nil {
		fmt.Println("Ошибка авторизации:", err)
		return ""
	}

	// Если требуется подтверждение номера
	if resp.ValidationSid != "" {
		fmt.Println("Требуется подтверждение номера телефона")
		// Можно сделать запрос на валидацию, но в Go проще попросить код
		v.Session.Get("https://api.vk.com/method/auth.validatePhone?sid=" + resp.ValidationSid + "&v=5.275")
		resp, _ = v.auth(login, password, false, "")
	}

	// Если нужен 2FA код
	if resp.Error == "need_validation" || strings.Contains(resp.ErrorDesc, "validation") {
		fmt.Print("Введите код из SMS (Если звонок - последние 4 цифры номера): ")
		var code string
		fmt.Scanln(&code)
		resp, err = v.auth(login, password, true, code)
		if err != nil {
			fmt.Println("Ошибка 2FA:", err)
			return ""
		}
	}

	if resp.AccessToken != "" {
		// Сохраняем токен
		v.Config["token"] = resp.AccessToken
		v.saveConfig()
		fmt.Println("Токен получен и сохранён!")
		return resp.AccessToken
	}

	fmt.Printf("Ошибка получения токена: %s\n", resp.ErrorDesc)
	return ""
}

// SendTokenToYourself отправляет токен в сообщения ВК
func (v *VKTokenGetter) SendTokenToYourself(token string, userID int) {
	if token == "" {
		return
	}
	params := url.Values{}
	params.Set("access_token", token)
	params.Set("message", fmt.Sprintf("Ваш токен: %s", token))
	params.Set("peer_id", fmt.Sprintf("%d", userID))
	params.Set("random_id", "0")
	params.Set("v", "5.131")

	resp, err := v.Session.PostForm("https://api.vk.com/method/messages.send", params)
	if err != nil {
		fmt.Println("Не удалось отправить токен в избранное")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(body), "error") {
		fmt.Println("Не удалось отправить токен в избранное")
	} else {
		fmt.Println("Токен отправлен в избранное")
	}
}

func main() {
	getter := NewVKTokenGetter()
	token := getter.GetToken()
	if token != "" {
		fmt.Printf("Ваш токен: %s\n", token)
	}
}
