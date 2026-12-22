package main

// Рабочий скелет загрузчика nozomi.la: теги -> .nozomi -> посты -> CDN.
// Пока всё в одном файле, чтобы просто запустилось; потом разнесёшь по пакетам.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go_proj/services/nozomila"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const downloadDir = "D:/img/"

var nozomiHeaders = http.Header{
	"User-Agent":      {"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:69.0) Gecko/20100101 Firefox/69.0"},
	"Accept":          {"text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7"},
	"Accept-Language": {"en-US,en;q=0.9"},
	"Referer":         {"https://nozomi.la/"},
}

// Прокси берётся из переменных окружения HTTP_PROXY/HTTPS_PROXY.
func newProxiedClient(media bool) *http.Client {
	proxyURL, err := url.Parse("socks5://127.0.0.1:10808")
	if err != nil {
		log.Fatal(err)
	}
	if media {
		return &http.Client{
			Transport: &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}}
	} else {
		return &http.Client{
			Timeout: 60 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			},
		}
	}
}

var client = newProxiedClient(false)
var mediaClient = newProxiedClient(true)

// ---------- наборы тегов ----------

type TagSet struct {
	Positive []string
	Extra    []string
	Negative []string
}

// ---------- пути (вся логика пересоздания id) ----------

// hashedPath: "a1b2c3d4e5" -> "5/d4/a1b2c3d4e5"
func hashedPath(id string) string {
	if len(id) < 3 {
		return id
	}
	return id[len(id)-1:] + "/" + id[len(id)-3:len(id)-1] + "/" + id
}

func tagFilepath(tag string) string {
	return "https://j.gold-usergeneratedcontent.net/nozomi/" + encodeTag(tag) + ".nozomi"
}

func postFilepath(id int) string {
	return "https://j.gold-usergeneratedcontent.net/post/" + hashedPath(fmt.Sprint(id)) + ".json"
}

func mediaFilepath(dataid, isVideo, mediaType string) string {
	subdomain, urlType := "w", "webp"
	switch {
	case isVideo != "":
		subdomain, urlType = "v", mediaType
	case mediaType == "gif":
		subdomain, urlType = "g", "gif"
	}
	return fmt.Sprintf("https://%s.gold-usergeneratedcontent.net/%s.%s", subdomain, hashedPath(dataid), urlType)
}

// ---------- теги: санитизация и энкодинг ----------

func sanitizeTag(tag string) (string, error) {
	s := strings.TrimSpace(strings.ToLower(tag))
	s = strings.Map(func(r rune) rune {
		switch r {
		case '/', '#', '%':
			return -1 // удалить
		}
		return r
	}, s)
	if s == "" || s[0] == '-' {
		return "", fmt.Errorf("тег %q не прошёл санитизацию", tag)
	}
	return s, nil
}

// encodeTag: символы ; / ? : @ = & -> %xx, hex в нижнем регистре
func encodeTag(tag string) string {
	var b strings.Builder
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		switch c {
		case ';', '/', '?', ':', '@', '=', '&':
			fmt.Fprintf(&b, "%%%x", c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// ---------- получение id постов из .nozomi ----------

func getPostIDs(tagURL string) ([]int, error) {
	req, err := http.NewRequest(http.MethodGet, tagURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header = nozomiHeaders
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // тег не найден — это не ошибка, просто пусто
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", tagURL, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(body)%4 != 0 {
		return nil, fmt.Errorf("%s: размер данных не кратен 4", tagURL)
	}
	ids := make([]int, 0, len(body)/4)
	for i := 0; i+4 <= len(body); i += 4 {
		ids = append(ids, int(binary.BigEndian.Uint32(body[i:])))
	}
	return ids, nil
}

// postURLsForTags: посты, где есть ХОТЯ БЫ ОДИН из тегов.
// Ровно как в питоне: ветки if/if там вместе добавляют все id,
// пересечения фактически нет — есть объединение, дубли чистит set выше.
func postURLsForTags(tags []string) ([]string, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	seen := make(map[int]struct{})
	for _, tag := range tags {
		san, err := sanitizeTag(tag)
		if err != nil {
			return nil, err
		}
		ids, err := getPostIDs(tagFilepath(san))
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			seen[id] = struct{}{}
		}
	}
	uniq := make([]int, 0, len(seen))
	for id := range seen {
		uniq = append(uniq, id)
	}
	sort.Ints(uniq)
	urls := make([]string, 0, len(uniq))
	for _, id := range uniq {
		urls = append(urls, postFilepath(id))
	}
	return urls, nil
}

// urlsList: positive ∪ extra
func urlsList(pos, extra []string) ([]string, error) {
	posURLs, err := postURLsForTags(pos)
	if err != nil {
		return nil, err
	}
	extraURLs, err := postURLsForTags(extra)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(posURLs)+len(extraURLs))
	for _, u := range posURLs {
		set[u] = struct{}{}
	}
	for _, u := range extraURLs {
		set[u] = struct{}{}
	}
	urls := make([]string, 0, len(set))
	for u := range set {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	return urls, nil
}

// ---------- посты ----------

type rawTag struct {
	Tag string `json:"tag"`
}

type rawMedia struct {
	DataID  string `json:"dataid"`
	Type    string `json:"type"`
	IsVideo string `json:"is_video"`
}

type rawPost struct {
	PostID    int        `json:"postid"`
	Date      string     `json:"date"`
	General   []rawTag   `json:"general"`
	Copyright []rawTag   `json:"copyright"`
	Character []rawTag   `json:"character"`
	Artist    []rawTag   `json:"artist"`
	ImageURLs []rawMedia `json:"imageurls"`
}

func (rp *rawPost) allTags() []string {
	var out []string
	for _, group := range [][]rawTag{rp.General, rp.Copyright, rp.Character, rp.Artist} {
		for _, t := range group {
			out = append(out, t.Tag)
		}
	}
	return out
}

var fullDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}-\d{1,6}$`)

func normDate(s string) string {
	// как в питоне: сначала "%Y-%m-%d %H:%M:%S-%f"
	if fullDateRe.MatchString(s) {
		if t, err := time.Parse("2006-01-02 15:04:05", s[:19]); err == nil {
			return t.Format("2006-01-02 150405")
		}
	}
	// ...затем "%Y-%m-%d"
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.Format("2006-01-02 150405")
	}
	// того, что не понял, — в лог: сразу будет видно реальный формат
	if s != "" {
		log.Printf("normDate: неизвестный формат даты: %q", s)
	}
	return "1990-01-01 000000"
}

var invalidNameChars = regexp.MustCompile(`[<>/:#%]`)

type Photo struct {
	Dir      string
	URL      string
	Filename string
	PostID   int
}

func getPosts(postURL string, neg map[string]bool) ([]Photo, error) {
	req, err := http.NewRequest(http.MethodGet, postURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header = nozomiHeaders
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", postURL, resp.StatusCode)
	}
	var rp rawPost
	if err := json.NewDecoder(resp.Body).Decode(&rp); err != nil {
		return nil, err
	}
	for _, t := range rp.allTags() {
		if neg[t] {
			return nil, nil // пост с негативным тегом — пропускаем
		}
	}
	d := normDate(rp.Date)
	photos := make([]Photo, 0, len(rp.ImageURLs))
	for i, m := range rp.ImageURLs {
		if m.DataID == "" {
			continue
		}
		fname := fmt.Sprintf("%s-%d-%s.%s", d, i+1, m.DataID, m.Type)
		fname = invalidNameChars.ReplaceAllString(fname, "")
		photos = append(photos, Photo{URL: mediaFilepath(m.DataID, m.IsVideo, m.Type), Filename: fname, PostID: rp.PostID})
	}
	return photos, nil
}

// ---------- скачивание (общий загрузчик) ----------

var postidsMu sync.Mutex

var stats struct {
	created, completed, failed, active int64
}
var fetchStats struct {
	jobsTotal   int64
	jobsDone    int64
	photosFound int64
}

var inProgress sync.Map // путь -> структура, защита от дублей

func downloader(photos <-chan Photo, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range photos {
		dest := filepath.Join(p.Dir, p.Filename)
		atomic.AddInt64(&stats.created, 1)
		if _, busy := inProgress.LoadOrStore(dest, struct{}{}); busy {
			continue // этот же файл качает другой воркер
		}
		atomic.AddInt64(&stats.active, 1)
		if err := download(p.URL, dest); err != nil {
			atomic.AddInt64(&stats.failed, 1)
			log.Printf("скачивание %s: %v", p.URL, err)
		} else {
			atomic.AddInt64(&stats.completed, 1)
			postidsMu.Lock()
			f, err := os.OpenFile(filepath.Join(p.Dir, "postids.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err == nil {
				fmt.Fprintln(f, p.PostID)
				f.Close()
			}
			postidsMu.Unlock()
		}
		atomic.AddInt64(&stats.active, -1)
		inProgress.Delete(dest)
	}
}

func download(url, dest string) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		err := downloadOnce(url, dest)
		if err == nil {
			return nil
		}
		lastErr = err
		if strings.Contains(err.Error(), "HTTP 404") || strings.Contains(err.Error(), "HTTP 410") {
			return err // файла нет — ретраить бессмысленно
		}
	}
	return lastErr
}

func downloadOnce(url, dest string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header = nozomiHeaders
	resp, err := mediaClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	for range 5 {
		if err := os.Rename(tmp, dest); err == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("не удалось переместить %s", tmp)
}

// ---------- postids.txt: не качать то, что уже скачано ----------

// loadExistingPostids читает postids.txt и возвращает множество уже скачанных id.
func loadExistingPostids(dir string) map[int]struct{} {
	b, err := os.ReadFile(filepath.Join(dir, "postids.txt"))
	if err != nil {
		return nil // файла нет — качаем всё, как в питоне "No urls from file"
	}
	set := make(map[int]struct{})
	for _, line := range strings.Fields(string(b)) {
		if id, err := strconv.Atoi(line); err == nil {
			set[id] = struct{}{}
		}
	}
	return set
}

// getPostidFromURL: postid — последний сегмент URL перед .json
func getPostidFromURL(postURL string) int {
	s := strings.TrimSuffix(postURL, ".json")
	if i := strings.LastIndex(s, "/"); i != -1 {
		if id, err := strconv.Atoi(s[i+1:]); err == nil {
			return id
		}
	}
	return 0
}

// filterURLs убирает посты, чей postid уже есть в postids.txt
func filterURLs(urls []string, existing map[int]struct{}) []string {
	if len(existing) == 0 {
		return urls
	}
	out := make([]string, 0, len(urls))
	for _, u := range urls {
		if _, ok := existing[getPostidFromURL(u)]; !ok {
			out = append(out, u)
		}
	}
	return out
}

// ---------- main ----------

func folderName(pos []string) string {
	re := regexp.MustCompile(`[<>/;,:\s]`)
	return re.ReplaceAllString(strings.Join(pos, ""), " ")
}

func negSet(neg []string) map[string]bool {
	m := make(map[string]bool, len(neg))
	for _, t := range neg {
		m[t] = true
	}
	return m
}

func main() {
	sets := nozomila.GetMulti(false)
	// ---------- тикер: живёт всю программу ----------
	stopTicker := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				jobsTotal := atomic.LoadInt64(&fetchStats.jobsTotal)
				jobsDone := atomic.LoadInt64(&fetchStats.jobsDone)
				photosFound := atomic.LoadInt64(&fetchStats.photosFound)
				created := atomic.LoadInt64(&stats.created)
				completed := atomic.LoadInt64(&stats.completed)
				failed := atomic.LoadInt64(&stats.failed)
				active := atomic.LoadInt64(&stats.active)
				fmt.Fprintf(os.Stderr,
					"\rПостов: %d/%d | Медиа найдено: %d || Скачано: %d, Ошибка: %d, Активно: %d, Осталось: %d      ",
					jobsDone, jobsTotal, photosFound,
					created, failed, active, created-completed-failed)
			case <-stopTicker:
				return
			}
		}
	}()

	// ---------- воркеры скачивания стартуют СРАЗУ ----------
	photos := make(chan Photo, 10000)
	var dlWG sync.WaitGroup
	for i := 0; i < 6; i++ {
		dlWG.Add(1)
		go downloader(photos, &dlWG)
	}

	// ---------- продюсер: теги -> посты -> фото в очередь ----------
	var fetchWG sync.WaitGroup
	sem := make(chan struct{}, 24) // 24 параллельных JSON-запроса
	for _, ts := range sets {
		dir := filepath.Join(downloadDir, folderName(ts.Positive))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
		urls, err := urlsList(ts.Positive, ts.Extra)
		if err != nil {
			log.Printf("теги %v: %v", ts.Positive, err)
			continue
		}
		existing := loadExistingPostids(dir)
		before := len(urls)
		urls = filterURLs(urls, existing)
		log.Printf("%v: %d постов, уже скачано %d, к загрузке %d",
			ts.Positive, before, before-len(urls), len(urls))

		atomic.AddInt64(&fetchStats.jobsTotal, int64(len(urls)))
		neg := negSet(ts.Negative)
		for _, u := range urls {
			sem <- struct{}{}
			fetchWG.Add(1)
			go func(u, dir string, neg map[string]bool) {
				defer fetchWG.Done()
				ph, err := getPosts(u, neg)
				<-sem // слот освобождаем ДО отправки в канал скачивания
				atomic.AddInt64(&fetchStats.jobsDone, 1)
				if err != nil {
					log.Printf("%s: %v", u, err)
					return
				}
				for i := range ph {
					ph[i].Dir = dir
				}
				atomic.AddInt64(&fetchStats.photosFound, int64(len(ph)))
				for _, p := range ph {
					photos <- p
				}
			}(u, dir, neg)
		}
	}

	fetchWG.Wait()
	close(photos) // сборка закончена — воркерам конец после опустошения очереди
	dlWG.Wait()
	close(stopTicker)
	fmt.Fprintln(os.Stderr)
	log.Printf("готово")
}
