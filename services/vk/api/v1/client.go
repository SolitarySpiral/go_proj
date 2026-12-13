package v1

import (
	"encoding/json"
	"fmt"
	"go_proj/services/vk/conf"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// Client — клиент для VK API
type Client struct {
	AccessToken string
	Version     string
	Version2    string
	Login       string
	Password    string
}
type APIError struct {
	Error struct {
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	} `json:"error"`
}

// NewClient — создаёт нового клиента и заполняет статичные поля запросов АПИ
func NewClient(token string) *Client {
	return &Client{
		AccessToken: token,
		Version:     conf.ApiVersion,
		Version2:    conf.ApiVersion2,
	}
}

func (c *Client) Call(rqtype string, method string, params url.Values, result interface{}) error {
	var req *http.Request
	var err error
	var params2 = make(url.Values)
	var apiURL string
	// Добавляем обязательные параметры
	params.Set("access_token", c.AccessToken)
	apiURL = "https://api.vk.ru/method/" + method + "?"
	switch rqtype {
	case "GET":
		{
			params.Set("v", c.Version)
			apiURL = apiURL + params.Encode()
			req, err = http.NewRequest(rqtype, apiURL, nil)
		}

	case "POST":
		{
			params2.Set("v", c.Version2)
			params2.Set("client_id", "6287487")
			body := strings.NewReader(params.Encode())
			apiURL = apiURL + params2.Encode()
			req, err = http.NewRequest(rqtype, apiURL, body)
		}
	}

	// // POST для методов с большим количеством параметров или загрузкой
	// if rqtype == "POST" {
	// 	params2.Set("v", c.Version2)
	// 	params2.Set("client_id", "6287487")
	// 	if method == "channels.getById" {
	// 		apiURL = "https://api.vk.com/method/" + method + "?" + params2.Encode()
	// 	} else {
	// 		apiURL = "https://api.vk.com/method/" + method
	// 	}
	// 	body := strings.NewReader(params.Encode())
	// 	fmt.Println(rqtype, apiURL, body)
	// 	req, err = http.NewRequest(rqtype, apiURL, body)
	// } else {
	// 	params.Set("v", c.Version)
	// 	// GET для остальных
	// 	apiURL := "https://api.vk.com/method/" + method + "?" + params.Encode()
	// 	req, err = http.NewRequest("GET", apiURL, nil)
	// }
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", "ru,en;q=0.9,en-GB;q=0.8,en-US;q=0.7")
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	req.Header.Set("dnt", "1")
	req.Header.Set("origin", "https://vk.ru")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://vk.ru/")
	req.Header.Set("sec-ch-ua", `"Microsoft Edge";v="147", "Not.A/Brand";v="8", "Chromium";v="147"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Windows"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-site")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36 Edg/147.0.0.0")
	if method == "chanels.getbyID" {
		req.Header.Set("cookie", "remixcurr_audio=null; remixmaudio=null; remixsf=1; remixdark_color_scheme=1; remixcolor_scheme_mode=auto; remixuacck=99e1ed21123713f944; remixsuc=1%3A; remixage18=1; remixnttpid=vk1.a.quPpTQ6Ny_PcTCxVtnnt1xpqlE7VuslQKD5aydkVXUz53vaapQnneuAtGH1Hxiqc7lqe1rdGF8b6ONALqjJJZGzPtYsjPObiVyTNnVOb2nZUWa6IOP07Ixt0Cjz1jhXDbXtLjbsF6x-b5tMinAcgPjA0QjqvM0u94a9-Li10pERfYy7Kub8H-PnMSeeShuHx%7Cvk1.a.4K4VPtMfp25goAxMwmmsogS6D5EtaYCM3U3zsHbBLzlY-Ay9XbO_xreh5StFK3vqHyvBLU16F_ff9x-FC2dZQ0Ex1NHFole4IwUPKtYRtZf1PUXCuSTAFe-bJX6l4N9Kapoq6ul_4vLBVfIBJi1vr4gi8ILqQbZA8WN4SrIgsaZh23qH29Tjl9ctxiPZiBc7; vkontakte_route=; remixstid=2024225623_Q12sRArFWlNncZjKsZhECeQTice5Su9Xky66NVksdNX; remixdmgr=1eec95395f78e64174f6122884c537b8bc9c4d99ad57c4755d828bc15e5f9ae8; remixlang=0; remixstlid=9093845449120592991_1DlMFWJedLWYMeoC3qhBXUlzjr7uLXAA1UwDC74PzZP; remixua=43%7C-1%7C208%7C997724538; remixpuad=1p_LvP7owjMOnNT8KbnGHIWEDhyIEN57CyRhT1DA990; remixsid=1_3_YpJL2NYNLvNLuDADse-a1YJ__gkHI4eRdz56WnUQXH6lpV_cBfwjlZD-0cFt4rhL0QUESLMhy8owB9c02fyw; prcl=18bee960c3f6e8; remixdt=7200; httoken=egsLEyugQ_SKPogdlLA_kVFPPP4HClPSeE4Fj3IgBEpk4e12EMMsR12zd6ZE0e3T4z627ob7lPCCYn823PZoPeaL_HD2fNCROkw_mmhaiWCPqCiKhBk8TffxZuzr6S-qBac")

	} else {
		req.Header.Set("cookie", "remixcurr_audio=null; remixmaudio=null; remixsf=1; remixdark_color_scheme=1; remixcolor_scheme_mode=auto; remixuacck=99e1ed21123713f944; remixsuc=1%3A; remixage18=1; remixnttpid=vk1.a.quPpTQ6Ny_PcTCxVtnnt1xpqlE7VuslQKD5aydkVXUz53vaapQnneuAtGH1Hxiqc7lqe1rdGF8b6ONALqjJJZGzPtYsjPObiVyTNnVOb2nZUWa6IOP07Ixt0Cjz1jhXDbXtLjbsF6x-b5tMinAcgPjA0QjqvM0u94a9-Li10pERfYy7Kub8H-PnMSeeShuHx%7Cvk1.a.4K4VPtMfp25goAxMwmmsogS6D5EtaYCM3U3zsHbBLzlY-Ay9XbO_xreh5StFK3vqHyvBLU16F_ff9x-FC2dZQ0Ex1NHFole4IwUPKtYRtZf1PUXCuSTAFe-bJX6l4N9Kapoq6ul_4vLBVfIBJi1vr4gi8ILqQbZA8WN4SrIgsaZh23qH29Tjl9ctxiPZiBc7; vkontakte_route=; remixstid=2024225623_Q12sRArFWlNncZjKsZhECeQTice5Su9Xky66NVksdNX; remixdmgr=1eec95395f78e64174f6122884c537b8bc9c4d99ad57c4755d828bc15e5f9ae8; remixua=43%7C-1%7C208%7C997724538; remixlang=0; remixstlid=9075409588178848921_Sfhnbue7rFyV5xjehuws8mZaJAmsJsizuRNFh3CIj7c; remixdt=7200; prcl=566ff66e096280; remixpuad=rfdyqFLkuDbGb6EM_BPMS-EbA_NuP_O5jYlPWtfnpy8; remixsid=1_E_PcE-gsRBXuDK9Vat7eQ9FlDhQ_bu0afH1mwM9iXZC3ifAK30rwL3VJMxJqiAFqCZMLkxLuT1sI1GMm_4EVrA; httoken=_EJBjD7YlRsyg1LVqDaT_QxU_NB5NQ8WuJLqUNCFvLKh4MU1TZQp0rLHLjJ2PuEuA6I1YvXtjyJ6wY2xwAmKPy3_4mpIure0g9wkc35QQQJX4jwFlPNMGEwH1g9gxCRTinM")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Читаем тело ответа
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	//Обработка ошибки ответа от вк
	var errResp APIError
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error.ErrorCode != 0 {
		return fmt.Errorf("VK API error %d: %s", errResp.Error.ErrorCode, errResp.Error.ErrorMsg)
	}

	// Десериализуем JSON в структуру. результат для обработки будет вне этой функции
	if err := json.Unmarshal(body, result); err != nil {
		return err
	}
	return nil
}
