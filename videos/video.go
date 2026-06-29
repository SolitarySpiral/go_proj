package main

import (
	"go_proj/vk"
)

func main() {
	//URL := "https://vkvd698.okcdn.ru/?expires=1776915580808&srcIp=77.222.106.255&pr=40&srcAg=CHROME&ms=176.112.172.142&type=2&sig=6-N_x4-szyk&ct=0&urls=185.180.203.144&clientType=13&appId=512000384397&zs=20%3B14&id=7697458793105"
	//url := "https://vkvideo.ru/video347458752_456239373"
	//url3 := "https://vkvd470.okcdn.ru/video.m3u8?cmd=videoPlayerCdn&expires=1776918935190&srcIp=77.222.106.255&pr=40&srcAg=CHROME&ch=-1335630616&ms=185.226.53.214&mid=6959803214016&type=4&sig=xI0fdD2qw6o&ct=8&urls=185.226.55.147&clientType=13&zs=20%3B14&id=7255411985110"
	//url4 := "https://vkvd566.okcdn.ru/video.m3u8?srcIp=77.222.106.255&pr=41&expires=1777120321323&srcAg=CHROME&fromCache=1&ch=1364263930&ms=45.136.21.224&mid=14279897131304&type=2&sig=fmQEAFENjkQ&ct=8&urls=185.226.55.158&clientType=15&zs=20%3B14&cmd=videoPlayerCdn&id=14585434606120"
	url5 := "https://vkvd566.okcdn.ru/?srcIp=77.222.106.255&pr=41&expires=1777120321323&srcAg=CHROME&fromCache=1&ms=45.136.21.224&type=3&sig=b1ru-08Ssfc&ct=0&urls=185.226.55.158&clientType=15&appId=512000384397&zs=20%3B14&id=14585434606120"
	//url := "https://vkvd464.okcdn.ru/video.m3u8?cmd=videoPlayerCdn&expires=1776920868747&srcIp=77.222.106.255&pr=41&srcAg=UNKNOWN&ch=1212963974&ms=185.226.52.197&mid=10274223499583&type=2&sig=a5QDOMwXll0&ct=8&urls=185.180.203.173&clientType=15&zs=20%3B14&id=9779230607935"
	//url6 := "https://vk.com/seeu3?z=clip-219265779_456240172"
	filepath := "D:/go_img/-219265779_456240116@2025-12-24_13-52-29.mp4"

	vk.DownloadVKVideo(url5, filepath)
}
