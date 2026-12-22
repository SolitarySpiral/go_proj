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
	"path/filepath"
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
			if flags.IsPhotos == true {
				albumMap, err := fetchAlbums(c, ownerId)
				if err != nil {
					fmt.Printf("Ошибка получения альбомов: %v\n", err)
				} else {
					params := contract.RqPhotosGet{
						OwnerID:    ownerId,
						AlbumID:    conf.AlbumWall,
						PhotoSizes: "1",
					}
					// fmt.Println("Сбор фото стены")
					// err = fetchPhotos(client, params, phototasks, &stats, albumMap)
					// if err != nil {
					// 	fmt.Printf("Ошибка получения фото стены: %v\n", err)
					// }

					fmt.Println("Сбор фото сохраненок")
					params.AlbumID = conf.AlbumSaved
					err = fetchPhotos(c, params, phototasks, &stats, albumMap)
					if err != nil {
						fmt.Printf("Ошибка получения фото сохраненок: %v\n", err)
					}

					fmt.Println("Сбор фото профиля")
					params.AlbumID = conf.AlbumProfile
					err = fetchPhotos(c, params, phototasks, &stats, albumMap)
					if err != nil {
						fmt.Printf("Ошибка получения фото профиля: %v\n", err)
					}

					fmt.Println("Сбор фото всех альбомов")
					err = fetchAllPhotos(c, params, phototasks, &stats, albumMap)
					if err != nil {
						fmt.Printf("Ошибка получения фото альбомов: %v\n", err)
					}
				}

			}
			if flags.Wall == true {
				params := contract.RqWallGet{
					Domain: ownerId,
				}
				err := fetchWall(c, params, phototasks, videotasks, &stats, flags)
				if err != nil {
					fmt.Printf("Ошибка fetchWall %s fetchwall:(%v)\n", err.Error(), params)
				}
			}
			if flags.Chanel == true {
				params := contract.RqChannelsGetHistory{
					ChannelID: ownerId,
				}
				err := fetchChanel(c, params, phototasks, videotasks, &stats)
				if err != nil {
					fmt.Printf("\nОшибка  %s\n", err)
				}
			}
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

func fetchPhotos(client *client.Client, params contract.RqPhotosGet, tasks chan<- downloader.PhotoTask, stats *downloader.DownloadStats, albumMap map[string]string) error {
	var folderTitle string

	ownerID, err := strconv.Atoi(params.OwnerID) // Строка в int

	//Определяем название папки для сохранения файлов
	switch {
	case err != nil, ownerID == 0:
		return fmt.Errorf("Некорректный параметр ownerid=%s", params.OwnerID)
	case ownerID < 0:
		resp, err := client.GroupsGetById(contract.RqGroupsGetById{GroupIds: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = params.OwnerID + "_" + resp.Response.Groups[0].Name
	case ownerID > 0:
		resp, err := client.UsersGet(contract.RqUsersGet{Userids: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = params.OwnerID + "_" + resp.Response[0].LastName + " " + resp.Response[0].FirstName
	}
	offset := 0
	count := 50
OUTER_LOOP: // Метка для выхода из всех циклов
	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)

		photos, err := client.PhotosGet(params)
		if err != nil {
			if strings.Contains(err.Error(), "Access denied") {
				fmt.Printf("Нет доступа к фото %s: %v\n", params.OwnerID, err)
				break OUTER_LOOP
			}
			return err // любая другая ошибка — не падаем, а выходим с ней
		}
		if photos.Response.Count == 0 {
			fmt.Printf("Фото нет: owner=%s\n", params.OwnerID)
			break
		}

		for _, photo := range photos.Response.Items {
			if photo.OrigPhoto.URL == "" {
				fmt.Printf("Ошибка при получении ссылки на фото(Нет orig url): %+v\n", photo)
				//stats.AddFailed()
			} else {
				albumTitle, ok := albumMap[fmt.Sprint(photo.AlbumID)]
				if !ok || albumTitle == "" {
					albumTitle = fmt.Sprintf("album_%d", photo.AlbumID)
				}
				tasks <- downloader.PhotoTask{
					URL:        photo.OrigPhoto.URL,
					AlbumTitle: filepath.Join(folderTitle, albumTitle),
					Filename: utils.FormatPhotoFilename(utils.PhotoItem{
						ID:      fmt.Sprint(photo.ID),
						OwnerID: fmt.Sprint(photo.OwnerID),
						Date:    int64(photo.Date),
						URL:     photo.OrigPhoto.URL,
					}),
				}
				stats.AddCreated()
			}
		}

		if offset > photos.Response.Count {
			break
		}
		offset += count
	}
	return nil
}

func fetchAllPhotos(client *client.Client, params contract.RqPhotosGet, tasks chan<- downloader.PhotoTask, stats *downloader.DownloadStats, albumMap map[string]string) error {
	var folderTitle string
	var err_msg error

	ownerID, err := strconv.Atoi(params.OwnerID) // Строка в int

	//Определяем название папки для сохранения файлов
	switch {
	case err != nil, ownerID == 0:
		return fmt.Errorf("Некорректный параметр ownerid=%s", params.OwnerID)
	case ownerID < 0:
		resp, err := client.GroupsGetById(contract.RqGroupsGetById{GroupIds: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = params.OwnerID + "_" + resp.Response.Groups[0].Name
	case ownerID > 0:
		resp, err := client.UsersGet(contract.RqUsersGet{Userids: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = resp.Response[0].LastName + " " + resp.Response[0].FirstName
	}

	offset := 0
	count := 50
OUTER_LOOP: // Метка для выхода из всех циклов
	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)

		photos, err := client.PhotosGetAll(params)
		switch {
		case err != nil:
			err_msg = fmt.Errorf("Ошибка при получении фото: %v", err)
			break OUTER_LOOP
		case photos.Response.Count == 0:
			err_msg = fmt.Errorf("Ошибка при получении фото (count= %d)", photos.Response.Count)
			break OUTER_LOOP
		}

		for _, photo := range photos.Response.Items {
			if photo.OrigPhoto.URL == "" {
				fmt.Printf("Ошибка при получении ссылки на фото(Нет orig url): %+v\n", photo)
				//stats.AddFailed()
			} else {
				albumTitle, ok := albumMap[fmt.Sprint(photo.AlbumID)]
				if !ok || albumTitle == "" {
					albumTitle = fmt.Sprintf("album_%d", photo.AlbumID)
				}
				tasks <- downloader.PhotoTask{
					URL:        photo.OrigPhoto.URL,
					AlbumTitle: filepath.Join(folderTitle, albumTitle),
					Filename: utils.FormatPhotoFilename(utils.PhotoItem{
						ID:      fmt.Sprint(photo.ID),
						OwnerID: fmt.Sprint(photo.OwnerID),
						Date:    int64(photo.Date),
						URL:     photo.OrigPhoto.URL,
					}),
				}
				stats.AddCreated()
			}
		}

		if offset > photos.Response.Count {
			break
		}
		offset += count
	}
	if err_msg != nil {
		return err_msg
	}
	return nil
}

func fetchAlbums(client *client.Client, ownerID string) (map[string]string, error) {
	params := contract.RqPhotosGetAlbums{
		OwnerID:    ownerID,
		NeedSystem: "1", // чтобы получить служебные альбомы (wall, saved, profile)
	}
	albums, err := client.PhotosGetAlbums(params)
	if err != nil {
		return nil, err
	}

	albumMap := make(map[string]string)
	for _, a := range albums.Response.Items {
		if a.ID != 0 && a.Title != "" {
			albumMap[fmt.Sprint(a.ID)] = a.Title
		}
	}
	// Добавляем стандартные, если вдруг не пришли
	albumMap[conf.AlbumWall] = conf.AlbumWall
	albumMap[conf.AlbumSaved] = conf.AlbumSaved
	albumMap[conf.AlbumProfile] = conf.AlbumProfile

	return albumMap, nil
}

func fetchChatPhotos(client *client.Client, params contract.RqMessagesGetHistoryAttachments, tasks chan<- downloader.PhotoTask, stats *downloader.DownloadStats) error {
	start_from := 0
	count := 50

	for {
		params.StartFrom = fmt.Sprintf("%d", start_from)
		params.Count = fmt.Sprintf("%d", count)

		photos, err := client.MessagesGetHistoryAttachments(params)
		if err != nil {
			return err
		}

		fmt.Printf("Получили элементов в запросе %d\n", len(photos.Response.Items))

		// Если нет элементов — выходим
		if len(photos.Response.Items) == 0 {
			break
		}
		//Определеяем альбом для загрузки
		var albumTitle string
		if len(photos.Response.Groups) > 0 && photos.Response.Groups[0].Name != "" {
			albumTitle = "Переписка с " + photos.Response.Groups[0].Name
		} else if len(photos.Response.Profiles) > 0 {
			albumTitle = "Переписка с " + photos.Response.Profiles[0].LastName + " " + photos.Response.Profiles[0].FirstName
		} else {
			albumTitle = "Переписка" // или оставить пустым
		}

		//Создает задачи для загрузчика
		for _, photo := range photos.Response.Items {
			tasks <- downloader.PhotoTask{
				URL:        photo.Attachment.Photo.OrigPhoto.URL,
				AlbumTitle: albumTitle,
				Filename: utils.FormatPhotoFilename(utils.PhotoItem{
					ID:      fmt.Sprint(photo.Attachment.Photo.ID),
					OwnerID: fmt.Sprint(photo.Attachment.Photo.OwnerID),
					Date:    int64(photo.Attachment.Photo.Date),
					URL:     photo.Attachment.Photo.OrigPhoto.URL,
				}),
			}
			atomic.AddInt64(&stats.Created, 1)
		}

		if photos.Response.NextFrom == "" {
			break
		} else {
			params.StartFrom = photos.Response.NextFrom
			fmt.Printf("Изменен start_from на %s\n", params.StartFrom)
		}
	}
	return nil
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
	count := 100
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
					//best := utils.BestPhotoURL(attachment.Photo)
					phototasks <- downloader.PhotoTask{
						URL:        attachment.Photo.OrigPhoto.URL,
						AlbumTitle: albumTitle,
						ItemType:   attachment.Type,
						Filename: utils.FormatPhotoFilename(utils.PhotoItem{
							ID:      fmt.Sprint(attachment.Photo.ID),
							OwnerID: fmt.Sprint(attachment.Photo.OwnerID),
							Date:    int64(attachment.Photo.Date),
							URL:     attachment.Photo.OrigPhoto.URL,
						}),
						Client: client.Http,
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
						fmt.Printf("\nОшибка при получении ссылки на видео: %v\n", err)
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

		//старый обработчки для стены
		if offset > resp.Response.Count {
			//fmt.Printf("Закончили:  %d count %d\n", len(photos.Response.Items), photos.Response.Count)
			break
		}
		offset += count

		//новый обработчки для стены
		// fmt.Printf("== Обрабатываем startFrom=%d , count=%d, items=%d ==\n", startFrom, count, len(resp.Response.Items))
		// switch {
		// case len(resp.Response.Items) < count:
		// 	// короткая страница — это конец ленты
		// 	break OUTER_LOOP
		// default:
		// 	startFrom += count
		// }
	}
	return nil
}

func fetchChanel(client *client.Client, params contract.RqChannelsGetHistory, phototasks chan<- downloader.PhotoTask, videotasks chan<- downloader.PhotoTask, stats *downloader.DownloadStats) error {
	offset := -1
	count := 30
	var lm int
	var albumTitle string

	byID, err := client.ChannelsGetByID(contract.RqChannelsGetByID{
		ChannelIDs: params.ChannelID,
	})
	//fmt.Printf("%v", byID)
	if err != nil {
		return fmt.Errorf("getById: %s", err.Error())
	}
	for _, it := range byID.Response.Items {
		fmt.Printf("\n== канал %q (id %d) Последнее сообщение cmid=%d ==\n", it.Channel.Title, it.Channel.ChannelID, it.LastMessage.Cmid)
		lm = it.LastMessage.Cmid
		albumTitle = it.Channel.Title
	}
	if albumTitle == "" {
		return fmt.Errorf("Не смогли получить название канал с id: %s\n", params.ChannelID)
	}
	albumTitle = utils.SanitizeFilename(albumTitle)

	time.Sleep(500 * time.Millisecond) // не долбим API подряд

	var videoRateLimiter = time.NewTicker(333 * time.Millisecond)

	// в цикле:
	var prevLm int
OUTER_LOOP:
	for {
		params.Offset = offset
		params.Count = count
		params.StartCmid = lm

		resp, err := client.ChannelsGetHistory(params)
		if err != nil {
			return err
		}
		// Если нет элементов — выходим
		if len(resp.Response.Items) == 0 {
			fmt.Printf("Элементов нет или закончились: %d\n", len(resp.Response.Items))
			break
		}

		//Создает задачи для загрузчика
		prevLm = lm
		for _, item := range resp.Response.Items {
			lm = item.Cmid
			for _, attachment := range item.Attachments {
				if attachment.Photo.OrigPhoto.URL != "" {
					// обработали фото — отправили
					phototasks <- downloader.PhotoTask{
						URL:        attachment.Photo.OrigPhoto.URL,
						AlbumTitle: params.ChannelID + "_" + albumTitle + "_Channel",
						ItemType:   attachment.Type,
						Filename: utils.FormatPhotoFilename(utils.PhotoItem{
							ID:      fmt.Sprint(attachment.Photo.ID),
							OwnerID: fmt.Sprint(attachment.Photo.OwnerID),
							Date:    int64(attachment.Photo.Date),
							URL:     attachment.Photo.OrigPhoto.URL,
						}),
					}
					atomic.AddInt64(&stats.Created, 1)
					lm = item.Cmid
				} else if attachment.Type == "video" {
					<-videoRateLimiter.C
					videoURL, err := client.GetURLVideo(contract.GetURLVideoParams{
						Attachmenttype: attachment.Type,
						Ownerid:        fmt.Sprint(attachment.Video.OwnerID),
						Videoid:        fmt.Sprint(attachment.Video.ID),
						TrackCode:      attachment.Video.TrackCode,
						AccessKey:      attachment.Video.AccessKey,
					})
					if err != nil {
						fmt.Printf("Ошибка при получении ссылки на видео: %v\n", err)
					}
					if videoURL != "" {
						videotasks <- downloader.PhotoTask{
							URL:        videoURL,
							AlbumTitle: params.ChannelID + "_" + albumTitle + "_Channel",
							ItemType:   attachment.Video.Type,
							Filename: utils.FormatPhotoFilename(utils.PhotoItem{
								ID:      fmt.Sprint(attachment.Video.ID),
								OwnerID: fmt.Sprint(attachment.Video.OwnerID),
								Date:    attachment.Video.Date,
								URL:     videoURL,
							}),
						}
						atomic.AddInt64(&stats.Created, 1)
						lm = item.Cmid
					} else {
						fmt.Printf("Видео пропущено: нет URL\n")
					}
				}
			}
		}
		//fmt.Printf("== Последнее сообщение cmid=%d , count=%d, items=%d ==\n", lm, count, len(resp.Response.Items))
		switch {
		case lm == prevLm:
			// страница вернула только курсорный пост — дальше идти некуда
			break OUTER_LOOP
		case len(resp.Response.Items) < count/3:
			// короткая страница — это конец ленты
			break OUTER_LOOP
		}
	}
	return nil
}
