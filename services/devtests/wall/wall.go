package main

import (
	"fmt"
	"go_proj/services/gotoken"
	"go_proj/services/vk/api/v2/client"
	"go_proj/services/vk/api/v2/contract"
	"go_proj/services/vk/cli"
	"go_proj/services/vk/conf"
	"go_proj/services/vk/downloader"
	"go_proj/services/vk/utils"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	flags := cli.ParseFlags()
	var stats downloader.DownloadStats
	go func() {
		ticker := time.NewTicker(conf.TkinterUpdTime * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			created := atomic.LoadInt64(&stats.Created)
			completed := atomic.LoadInt64(&stats.Completed)
			active := atomic.LoadInt64(&stats.Active)
			failed := atomic.LoadInt64(&stats.Failed)
			fmt.Fprintf(os.Stderr, "\rСоздано: %d, Скачано: %d, Ошибка: %d, Активно: %d, Осталось: %d ",
				created, completed, failed, active, created-completed-failed)
		}
	}()

	vkconf := gotoken.NewVKTokenGetter()
	vkconf.LoadConfig()
	c := client.NewClient(vkconf.Config["token"], vkconf.Config["cookies"])

	phototasks := make(chan downloader.PhotoTask, conf.ChanelSize)
	videotasks := make(chan downloader.PhotoTask, conf.ChanelSize)
	var wg sync.WaitGroup
	wg.Go(func() {
		ownerIds := strings.SplitSeq(flags.OwnerID, ",")
		for ownerId := range ownerIds {

			//сбор из альбомов
			// if flags.IsPhotos == true {
			// 	albumMap, err := fetchAlbums(c, ownerId)
			// 	if err != nil {
			// 		fmt.Printf("Ошибка получения альбомов: %v\n", err)
			// 	} else {
			// 		params := contract.RqPhotosGet{
			// 			OwnerID:    ownerId,
			// 			AlbumID:    conf.AlbumWall,
			// 			PhotoSizes: "1",
			// 		}
			// 		// fmt.Println("Сбор фото стены")
			// 		// err = fetchPhotos(client, params, phototasks, &stats, albumMap)
			// 		// if err != nil {
			// 		// 	fmt.Printf("Ошибка получения фото стены: %v\n", err)
			// 		// }

			// 		fmt.Println("Сбор фото сохраненок")
			// 		params.AlbumID = conf.AlbumSaved
			// 		err = fetchPhotos(c, params, phototasks, &stats, albumMap)
			// 		if err != nil {
			// 			fmt.Printf("Ошибка получения фото сохраненок: %v\n", err)
			// 		}

			// 		fmt.Println("Сбор фото профиля")
			// 		params.AlbumID = conf.AlbumProfile
			// 		err = fetchPhotos(c, params, phototasks, &stats, albumMap)
			// 		if err != nil {
			// 			fmt.Printf("Ошибка получения фото профиля: %v\n", err)
			// 		}

			// 		fmt.Println("Сбор фото всех альбомов")
			// 		err = fetchAllPhotos(c, params, phototasks, &stats, albumMap)
			// 		if err != nil {
			// 			fmt.Printf("Ошибка получения фото альбомов: %v\n", err)
			// 		}
			// 	}

			// }
			if flags.Wall == true {
				params := contract.RqWallGet{
					Domain: ownerId,
				}
				err := fetchWall(c, params, phototasks, videotasks, &stats, flags)
				if err != nil {
					fmt.Printf("Ошибка fetchWall %s fetchwall:(%v)\n", err.Error(), params)
				}
			}
			// if flags.Chanel == true {
			// 	params := contract.RqChannelsGetHistory{
			// 		ChannelID: ownerId,
			// 	}
			// 	err := fetchChanel(c, params, phototasks, videotasks, &stats)
			// 	if err != nil {
			// 		fmt.Printf("Ошибка  %s\n", err)
			// 	}
			// }
			fmt.Printf("\nЗавершили сбор   %s\n", ownerId)
		}
		close(phototasks)
		close(videotasks)
	})

	downloader.StartDownloaders(phototasks, videotasks, &stats)

	wg.Wait() // ждём, пока producer закончит
	defer c.PersistCookies()
	fmt.Println("\nГотово")
}

func fetchWall(client *client.Client, params contract.RqWallGet, phototasks chan<- downloader.PhotoTask, videotasks chan<- downloader.PhotoTask, stats *downloader.DownloadStats, flag *cli.Flags) error {
	var albumTitle string

	ownerID, err := strconv.Atoi(params.Domain) // Строка в int

	//Определяем название папки для сохранения файлов
	switch {
	case err != nil, ownerID == 0:
		return fmt.Errorf("Некорректный параметр ownerid=%s", params.Domain)
	case ownerID < 0:
		resp, err := client.GroupsGetById(contract.RqGroupsGetById{GroupIds: params.Domain})
		if err != nil {
			return fmt.Errorf("Ошибка получения группы ownerid=%s: %s", params.Domain, err.Error())
		}
		albumTitle = params.Domain + "_" + resp.Response.Groups[0].Name
		resp2, err := client.GroupsGetUserAgeConfirmationStatus(contract.RqGroupsGetUserAgeConfirmationStatus{GroupId: params.Domain})
		if err != nil && resp2.Response.IsAgeConfirmed == false {
			return fmt.Errorf("Ошибка подтверждения возраста ownerid=%s: %s", params.Domain, err.Error())
		}
	case ownerID > 0:
		resp, err := client.UsersGet(contract.RqUsersGet{Userids: params.Domain})
		if err != nil {
			return err
		}
		albumTitle = resp.Response[0].LastName + " " + resp.Response[0].FirstName
	}
	albumTitle = utils.SanitizeFilename(albumTitle)

	offset := 0
	count := 10
	startFrom := 0
	var videoRateLimiter = time.NewTicker(time.Second / conf.VideoRequestsPerSecond)

	// в цикле:
OUTER_LOOP: // Метка для выхода из всех циклов
	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)
		params.StartFrom = startFrom

		resp, err := client.WallGet(params)
		if err != nil {
			return fmt.Errorf("Ошибка получения постов стены: %v", err)
		}
		// Если нет элементов — выходим
		if len(resp.Response.Items) == 0 {
			break OUTER_LOOP
		}

		//Создает задачи для загрузчика

		for _, item := range resp.Response.Items {
			// Проверяем дату поста ДО обработки вложений
			if flag.Date.Unix() > int64(item.Date) {
				break OUTER_LOOP // Выходим из ВСЕХ циклов
			}

			for _, attachment := range item.Attachments {
				if attachment.Photo.OrigPhoto.URL != "" {
					// обработали фото — отправили
					best := utils.BestPhotoURL(attachment.Photo)
					phototasks <- downloader.PhotoTask{
						URL:        best, //attachment.Photo.OrigPhoto.URL,
						AlbumTitle: albumTitle,
						ItemType:   attachment.Type,
						Filename: utils.FormatPhotoFilename(utils.PhotoItem{
							ID:      fmt.Sprint(attachment.Photo.ID),
							OwnerID: fmt.Sprint(attachment.Photo.OwnerID),
							Date:    int64(attachment.Photo.Date),
							URL:     best, //attachment.Photo.OrigPhoto.URL,
						}),
					}
					stats.AddCreated()
				} else if attachment.Video.OwnerID != 0 && attachment.Video.ID != 0 {
					<-videoRateLimiter.C
					videoURL, err := client.GetURLVideo(contract.GetURLVideoParams{
						Attachmenttype: attachment.Type,
						Ownerid:        fmt.Sprint(attachment.Video.OwnerID),
						Videoid:        fmt.Sprint(attachment.Video.ID),
					})
					if err != nil {
						fmt.Printf("Ошибка при получении ссылки на видео: %v\n", err)
					}
					if videoURL != "" {
						videotasks <- downloader.PhotoTask{
							URL:        videoURL,
							AlbumTitle: albumTitle,
							ItemType:   attachment.Video.Type,
							Filename: utils.FormatPhotoFilename(utils.PhotoItem{
								ID:      fmt.Sprint(attachment.Video.ID),
								OwnerID: fmt.Sprint(attachment.Video.OwnerID),
								Date:    attachment.Video.Date,
								URL:     videoURL,
							}),
						}
						stats.AddCreated()
					}
				}
			}
		}
		fmt.Printf("== Обрабатываем startFrom=%d , count=%d, items=%d ==\n", startFrom, count, len(resp.Response.Items))
		switch {
		case len(resp.Response.Items) < count:
			// короткая страница — это конец ленты
			break OUTER_LOOP
		default:
			startFrom += count
		}
	}
	return nil
}
