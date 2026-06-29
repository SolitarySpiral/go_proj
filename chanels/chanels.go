package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

func main() {
	client := &http.Client{}
	var data = strings.NewReader(`channel_ids=-230954071&access_token=vk1.a.mRwwQPLfBA5FkxcCSnenJ3gTr1DIKbEFowYR9NjUlVHxyUM-HQEiLH-_-LCLuyc-OztMxohmFFm6cMoeq_wn6iMqqsVnC0vPsL8RYKfPEe2psVxsFuqvG4YUcqkhs-YZBeddP4DvViADK8T2cjXUa0kSPVTl4XrzGoeWrOE5W5OMIZPFbxT8XxlwLeGixSHl`)
	req, err := http.NewRequest("POST", "https://api.vk.com/method/channels.getById?v=5.275&client_id=6287487", data)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", "ru,en;q=0.9,en-GB;q=0.8,en-US;q=0.7")
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	req.Header.Set("dnt", "1")
	req.Header.Set("origin", "https://vk.com")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://vk.com/")
	req.Header.Set("sec-ch-ua", `"Microsoft Edge";v="147", "Not.A/Brand";v="8", "Chromium";v="147"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Windows"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-site")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36 Edg/147.0.0.0")
	req.Header.Set("cookie", "remixcurr_audio=null; remixmaudio=null; remixsf=1; remixdark_color_scheme=1; remixcolor_scheme_mode=auto; remixuacck=99e1ed21123713f944; remixsuc=1%3A; remixage18=1; remixnttpid=vk1.a.quPpTQ6Ny_PcTCxVtnnt1xpqlE7VuslQKD5aydkVXUz53vaapQnneuAtGH1Hxiqc7lqe1rdGF8b6ONALqjJJZGzPtYsjPObiVyTNnVOb2nZUWa6IOP07Ixt0Cjz1jhXDbXtLjbsF6x-b5tMinAcgPjA0QjqvM0u94a9-Li10pERfYy7Kub8H-PnMSeeShuHx%7Cvk1.a.4K4VPtMfp25goAxMwmmsogS6D5EtaYCM3U3zsHbBLzlY-Ay9XbO_xreh5StFK3vqHyvBLU16F_ff9x-FC2dZQ0Ex1NHFole4IwUPKtYRtZf1PUXCuSTAFe-bJX6l4N9Kapoq6ul_4vLBVfIBJi1vr4gi8ILqQbZA8WN4SrIgsaZh23qH29Tjl9ctxiPZiBc7; vkontakte_route=; remixstid=2024225623_Q12sRArFWlNncZjKsZhECeQTice5Su9Xky66NVksdNX; remixdmgr=1eec95395f78e64174f6122884c537b8bc9c4d99ad57c4755d828bc15e5f9ae8; remixua=43%7C-1%7C208%7C997724538; remixlang=0; remixstlid=9075409588178848921_Sfhnbue7rFyV5xjehuws8mZaJAmsJsizuRNFh3CIj7c; remixdt=7200; prcl=566ff66e096280; remixpuad=rfdyqFLkuDbGb6EM_BPMS-EbA_NuP_O5jYlPWtfnpy8; remixsid=1_E_PcE-gsRBXuDK9Vat7eQ9FlDhQ_bu0afH1mwM9iXZC3ifAK30rwL3VJMxJqiAFqCZMLkxLuT1sI1GMm_4EVrA; httoken=_EJBjD7YlRsyg1LVqDaT_QxU_NB5NQ8WuJLqUNCFvLKh4MU1TZQp0rLHLjJ2PuEuA6I1YvXtjyJ6wY2xwAmKPy3_4mpIure0g9wkc35QQQJX4jwFlPNMGEwH1g9gxCRTinM")
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", bodyText)
}
