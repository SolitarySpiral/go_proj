package client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"go_proj/services/gotoken"
)

type Client struct {
	Http   *http.Client
	jar    http.CookieJar
	config map[string]string
	tg     *gotoken.VKTokenGetter
}

func NewClient(token, cookies string) *Client {
	tg := gotoken.NewVKTokenGetter()
	tg.LoadConfig()

	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatal(err)
	}

	c := &Client{
		Http:   &http.Client{Timeout: 30 * time.Second, Jar: jar},
		jar:    jar,
		config: tg.Config,
		tg:     tg,
	}
	c.seedCookies()
	return c
}

func (c *Client) seedCookies() {
	u, err := url.Parse("https://vk.ru/")
	if err != nil {
		return
	}

	// Список служебных ключей, которые НЕ являются куками
	nonCookieKeys := map[string]bool{
		"token":       true,
		"temp_token":  true,
		"version":     true,
		"old_version": true,
		"clientID":    true,
		"baseURL":     true,
		"ua":          true,
		"debug":       true,
		"expires":     true,
		"login":       true,
		"password":    true,
	}

	var seeds []*http.Cookie

	// Если есть сырая строка cookies — используем её
	if line := c.config["cookies"]; line != "" {
		seeds = parseCookieLine(line)
	} else {
		// Иначе берём все ключи из конфига, кроме служебных
		for k, v := range c.config {
			if nonCookieKeys[k] || v == "" {
				continue
			}
			seeds = append(seeds, &http.Cookie{Name: k, Value: v})
		}
	}

	for _, ck := range seeds {
		ck.Domain = ".vk.ru"
		ck.Path = "/"
	}
	c.jar.SetCookies(u, seeds)
}

// func (c *Client) seedCookies() {
// 	u, err := url.Parse("https://vk.ru/")
// 	if err != nil {
// 		log.Println("seedCookies: url parse error:", err)
// 		return
// 	}
// 	var seeds []*http.Cookie
// 	if line := c.config["cookies"]; line != "" {
// 		seeds = parseCookieLine(line)
// 		log.Printf("seedCookies: parsed %d cookies from config[\"cookies\"]\n", len(seeds))
// 	} else {
// 		if v := c.config["p"]; v != "" {
// 			seeds = append(seeds, &http.Cookie{Name: "p", Value: v})
// 			log.Println("seedCookies: added p from config")
// 		}
// 		if v := c.config["remixsid"]; v != "" {
// 			seeds = append(seeds, &http.Cookie{Name: "remixsid", Value: v})
// 			log.Println("seedCookies: added remixsid from config")
// 		}
// 		seeds = append(seeds, &http.Cookie{Name: "remixage18", Value: "1"})
// 		log.Printf("seedCookies: added remixage18=1, total seeds: %d\n", len(seeds))
// 	}
// 	for _, ck := range seeds {
// 		ck.Domain = ".vk.ru"
// 		ck.Path = "/"
// 	}
// 	c.jar.SetCookies(u, seeds)

// 	// Проверяем, что реально в банке
// 	saved := c.jar.Cookies(u)
// 	log.Printf("seedCookies: jar now has %d cookies for vk.ru\n", len(saved))
// 	for _, ck := range saved {
// 		log.Printf("  - %s=%s (domain=%s)\n", ck.Name, ck.Value, ck.Domain)
// 	}
// }

// parseCookieLine — разбор сырой строки заголовка Cookie из DevTools.
func parseCookieLine(line string) []*http.Cookie {
	var out []*http.Cookie
	for _, part := range strings.Split(line, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out = append(out, &http.Cookie{Name: k, Value: v})
	}
	return out
}

// syncCookiesFromJar — зеркалит свежие куки из банки в config (в памяти).
// Важно для RefreshToken: он берёт p/remixsid из config, и они должны быть живыми.
func (c *Client) syncCookiesFromJar() {
	u, err := url.Parse("https://vk.ru/")
	if err != nil {
		return
	}
	for _, ck := range c.jar.Cookies(u) {
		c.config[ck.Name] = ck.Value
	}
}

// PersistCookies — сброс куки на диск, чтобы при следующем запуске
// не вставлять их из браузера заново. Вызывай defer'ом в main и после рефрешей.
func (c *Client) PersistCookies() {
	c.syncCookiesFromJar()
	c.tg.SaveConfig() //— как называется метод сохранения конфига в gotoken, тем и дерни
}

// refresh — держит gotoken и банку в согласии:
// сначала отдаём рефрешу свежие куки из банки, потом сейм в банку то, что рефреш принёс в config.
func (c *Client) refresh() error {
	c.syncCookiesFromJar()
	if err := c.tg.RefreshToken(); err != nil {
		return err
	}
	c.seedCookies()
	return nil
}

func (c *Client) Call(method string, params url.Values, result interface{}) error {
	var req *http.Request
	var err error
	var urlparams = make(url.Values)

	var token string
	var ok bool

	switch method {
	case "wall.get":
		urlparams.Set("v", c.config["old_version"])
		token = c.config["token"]
	default:
		urlparams.Set("v", c.config["version"])
		token, ok = c.config["temp_token"]
		if !ok {
			if err := c.tg.RefreshToken(); err != nil {
				log.Fatal(err.Error())
			}
		}
		if c.tg.ExpiresSoon(c.config, 60) {
			if err := c.tg.RefreshToken(); err != nil {
				log.Fatal(err.Error())
			}
		}
		token = c.config["temp_token"]
	}

	urlparams.Set("client_id", c.config["clientID"])
	endpoint := c.config["baseURL"] + method + "?" + urlparams.Encode()

	params.Set("access_token", token)

	// switch method {
	// case "channels.getHistory", "channels.getById", "video.get", "wall.get":
	// 	token, ok := c.config["temp_token"]
	// 	if !ok {
	// 		if err := c.tg.RefreshToken(); err != nil {
	// 			log.Fatal(err.Error())
	// 		}
	// 	}
	// 	if c.tg.ExpiresSoon(c.config, 60) {
	// 		if err := c.tg.RefreshToken(); err != nil {
	// 			log.Fatal(err.Error())
	// 		}
	// 	}
	// 	token = c.config["temp_token"]
	// 	params.Set("access_token", token)
	// default:
	// 	params.Set("access_token", c.config["token"])
	// }

	bodyStr := params.Encode() // сохраняем строку тела: Reader одноразовый, а печатать надо
	data := strings.NewReader(bodyStr)
	req, err = http.NewRequest(http.MethodPost, endpoint, data)

	req.Header.Set("User-Agent", c.config["ua"])
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Origin", "https://vk.ru")
	req.Header.Set("Referer", "https://vk.ru/")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if c.config["debug"] == "1" {
		dumpRequest(req, bodyStr)
		fmt.Println("  [jar отдаст для этого URL]:")
		for _, ck := range c.jar.Cookies(req.URL) {
			fmt.Printf("    %s=%s\n", ck.Name, ck.Value)
		}
	}

	resp, err := c.Http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Читаем тело ответа
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if c.config["debug"] == "1" {
		dumpResponse(resp, raw)
	}

	// К этому моменту банка уже обновилась из Set-Cookie —
	// зеркалим в config, чтобы следующий RefreshToken взял живые куки.
	c.syncCookiesFromJar()

	//Обработка ошибки ответа от вк
	var vkErr struct {
		Error struct {
			Code int    `json:"error_code"`
			Msg  string `json:"error_msg"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &vkErr); err == nil && vkErr.Error.Msg != "" {
		return fmt.Errorf("vk api error %d: %s", vkErr.Error.Code, vkErr.Error.Msg)
	}

	// Десериализуем JSON в структуру. результат для обработки будет вне этой функции
	if err := json.Unmarshal(raw, result); err != nil {
		return err
	}
	return nil
}

func dumpRequest(req *http.Request, body string) {
	fmt.Println("================== VK REQUEST ==================")
	fmt.Printf("%s %s\n", req.Method, req.URL.String()) // URL уже содержит v и client_id
	fmt.Printf("body (raw): %s\n", body)
	if vals, err := url.ParseQuery(body); err == nil { // и то же самое построчно, читательно
		for k, v := range vals {
			fmt.Printf("  param %-14s = %s\n", k, strings.Join(v, ","))
		}
	}
	for k, v := range req.Header {
		fmt.Printf("  header %s: %s\n", k, strings.Join(v, "; "))
	}
	fmt.Println("=================================================")
}

func dumpResponse(resp *http.Response, raw []byte) {
	fmt.Println("================== VK RESPONSE ==================")
	fmt.Printf("status: %s\n", resp.Status)
	for k, v := range resp.Header {
		fmt.Printf("  header %s: %s\n", k, strings.Join(v, "; "))
	}
	fmt.Printf("body: %s\n", string(raw))
	fmt.Println("==================================================")
}
