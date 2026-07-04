package main

import (
	"fmt"
	"go_proj/gotoken"
	"go_proj/vk"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	flags := vk.ParseFlags()
	var stats vk.DownloadStats
	go func() {
		ticker := time.NewTicker(vk.TkinterUpdTime * time.Second)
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
	client := vk.NewClient(vkconf.Config["token"])

	phototasks := make(chan vk.PhotoTask, vk.ChanelSize)
	videotasks := make(chan vk.PhotoTask, vk.ChanelSize)
	var wg sync.WaitGroup
	wg.Go(func() {
		ownerIds := strings.SplitSeq(flags.OwnerID, ",")
		for ownerId := range ownerIds {

			//сбор из альбомов
			if flags.IsPhotos == true {
				albumMap, err := fetchAlbums(client, ownerId)
				if err != nil {
					fmt.Printf("Ошибка получения альбомов: %v\n", err)
					return
				}
				params := vk.PhotosGetParams{
					OwnerID:    ownerId,
					AlbumID:    vk.AlbumWall,
					PhotoSizes: "1",
				}
				fmt.Println("Сбор фото стены")
				err = fetchPhotos(client, params, phototasks, &stats, albumMap)
				if err != nil {
					fmt.Printf("Ошибка получения фото стены: %v\n", err)
					return
				}
				fmt.Println("Сбор фото сохраненок")
				params.AlbumID = vk.AlbumSaved
				err = fetchPhotos(client, params, phototasks, &stats, albumMap)
				if err != nil {
					fmt.Printf("Ошибка получения фото сохраненок: %v\n", err)
					return
				}
				fmt.Println("Сбор фото профиля")
				params.AlbumID = vk.AlbumProfile
				err = fetchPhotos(client, params, phototasks, &stats, albumMap)
				if err != nil {
					fmt.Printf("Ошибка получения фото профиля: %v\n", err)
					return
				}
				fmt.Println("Сбор фото всех альбомов")
				err = fetchAllPhotos(client, params, phototasks, &stats, albumMap)
				if err != nil {
					fmt.Printf("Ошибка получения фото альбомов: %v\n", err)
					return
				}
			}
			if flags.Wall == true {
				params := vk.WallGetParams{
					Domain: ownerId,
				}
				err := fetchWall(client, params, phototasks, videotasks, &stats, flags)
				if err != nil {
					fmt.Printf("Ошибка  %s\n", err)
				}
			}
			if flags.Chanel == true {
				params := vk.ChanelsGetHistoryParams{
					ChannelId: ownerId,
				}
				err := fetchChanel(client, params, phototasks, videotasks, &stats)
				if err != nil {
					fmt.Printf("Ошибка  %s\n", err)
				}
			}
			fmt.Printf("\nЗавершили сбор   %s\n", ownerId)
		}
		close(phototasks)
		close(videotasks)
	})

	vk.StartDownloaders(phototasks, videotasks, &stats)

	wg.Wait() // ждём, пока producer закончит
	fmt.Println("\nГотово")
}

func fetchPhotos(client *vk.Client, params vk.PhotosGetParams, tasks chan<- vk.PhotoTask, stats *vk.DownloadStats, albumMap map[string]string) error {
	var folderTitle string

	ownerID, err := strconv.Atoi(params.OwnerID) // Строка в int

	//Определяем название папки для сохранения файлов
	switch {
	case err != nil, ownerID == 0:
		return fmt.Errorf("Некорректный параметр ownerid=%s", params.OwnerID)
	case ownerID < 0:
		resp, err := client.GroupsGetById(vk.GroupsGetByIdParams{GroupId: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = params.OwnerID + "_" + resp.Response.Groups[0].Name
	case ownerID > 0:
		resp, err := client.UsersGet(vk.UsersGetParams{User_Ids: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = params.OwnerID + "_" + resp.Response[0].LastName + " " + resp.Response[0].FirstName
	}
	offset := 0
	count := 50

	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)

		photos, err := client.PhotosGet(params)
		switch {
		case err != nil:
			panic(fmt.Errorf("Ошибка при получении фото: %v", err))
		case photos.Response.Count == 0:
			return fmt.Errorf("Ошибка при получении фото (count= %d)", photos.Response.Count)
		}

		for _, photo := range photos.Response.Items {
			if photo.OrigPhoto.URL == "" {
				fmt.Printf("Ошибка при получении ссылки на фото: %+v\n", photo)
				stats.AddFailed()
			} else {
				albumTitle, ok := albumMap[fmt.Sprint(photo.AlbumID)]
				if !ok || albumTitle == "" {
					albumTitle = fmt.Sprintf("album_%d", photo.AlbumID)
				}
				tasks <- vk.PhotoTask{
					URL:        photo.OrigPhoto.URL,
					AlbumTitle: filepath.Join(folderTitle, albumTitle),
					Filename: vk.FormatPhotoFilename(vk.PhotoItem{
						ID:      fmt.Sprint(photo.ID),
						OwnerID: fmt.Sprint(photo.OwnerID),
						Date:    photo.Date,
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

func fetchAllPhotos(client *vk.Client, params vk.PhotosGetParams, tasks chan<- vk.PhotoTask, stats *vk.DownloadStats, albumMap map[string]string) error {
	var folderTitle string

	ownerID, err := strconv.Atoi(params.OwnerID) // Строка в int

	//Определяем название папки для сохранения файлов
	switch {
	case err != nil, ownerID == 0:
		return fmt.Errorf("Некорректный параметр ownerid=%s", params.OwnerID)
	case ownerID < 0:
		resp, err := client.GroupsGetById(vk.GroupsGetByIdParams{GroupId: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = params.OwnerID + "_" + resp.Response.Groups[0].Name
	case ownerID > 0:
		resp, err := client.UsersGet(vk.UsersGetParams{User_Ids: params.OwnerID})
		if err != nil {
			return err
		}
		folderTitle = resp.Response[0].LastName + " " + resp.Response[0].FirstName
	}

	offset := 0
	count := 50

	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)

		photos, err := client.PhotosGetAll(params)
		switch {
		case err != nil:
			return fmt.Errorf("Ошибка при получении фото: %v", err)
		case photos.Response.Count == 0:
			return fmt.Errorf("Ошибка при получении фото (count= %d)", photos.Response.Count)
		}

		for _, photo := range photos.Response.Items {
			if photo.OrigPhoto.URL == "" {
				fmt.Printf("Ошибка при получении ссылки на фото: %+v\n", photo)
				stats.AddFailed()
			} else {
				albumTitle, ok := albumMap[fmt.Sprint(photo.AlbumID)]
				if !ok || albumTitle == "" {
					albumTitle = fmt.Sprintf("album_%d", photo.AlbumID)
				}
				tasks <- vk.PhotoTask{
					URL:        photo.OrigPhoto.URL,
					AlbumTitle: filepath.Join(folderTitle, albumTitle),
					Filename: vk.FormatPhotoFilename(vk.PhotoItem{
						ID:      fmt.Sprint(photo.ID),
						OwnerID: fmt.Sprint(photo.OwnerID),
						Date:    photo.Date,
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

func fetchAlbums(client *vk.Client, ownerID string) (map[string]string, error) {
	params := vk.PhotosGetAlbumsParams{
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
	albumMap[vk.AlbumWall] = vk.AlbumWall
	albumMap[vk.AlbumSaved] = vk.AlbumSaved
	albumMap[vk.AlbumProfile] = vk.AlbumProfile

	return albumMap, nil
}

func fetchChatPhotos(client *vk.Client, params vk.MessagesGetHistoryAttachmentsParams, tasks chan<- vk.PhotoTask, stats *vk.DownloadStats) error {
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
			tasks <- vk.PhotoTask{
				URL:        photo.Attachment.Photo.OrigPhoto.URL,
				AlbumTitle: albumTitle,
				Filename: vk.FormatPhotoFilename(vk.PhotoItem{
					ID:      photo.Attachment.Photo.ID,
					OwnerID: photo.Attachment.Photo.OwnerID,
					Date:    photo.Attachment.Photo.Date,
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

func fetchWall(client *vk.Client, params vk.WallGetParams, phototasks chan<- vk.PhotoTask, videotasks chan<- vk.PhotoTask, stats *vk.DownloadStats, flag *vk.Flags) error {
	var albumTitle string

	ownerID, err := strconv.Atoi(params.Domain) // Строка в int

	//Определяем название папки для сохранения файлов
	switch {
	case err != nil, ownerID == 0:
		return fmt.Errorf("Некорректный параметр ownerid=%s", params.Domain)
	case ownerID < 0:
		resp, err := client.GroupsGetById(vk.GroupsGetByIdParams{GroupId: params.Domain})
		if err != nil {
			return err
		}
		albumTitle = params.Domain + "_" + resp.Response.Groups[0].Name
	case ownerID > 0:
		resp, err := client.UsersGet(vk.UsersGetParams{User_Ids: params.Domain})
		if err != nil {
			return err
		}
		albumTitle = resp.Response[0].LastName + " " + resp.Response[0].FirstName
	}
	albumTitle = vk.SanitizeFilename(albumTitle)

	offset := 0
	count := 100
	var videoRateLimiter = time.NewTicker(time.Second / vk.VideoRequestsPerSecond)

	// в цикле:
OUTER_LOOP: // Метка для выхода из всех циклов
	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)

		photos, err := client.WallGet(params)
		if err != nil {
			return fmt.Errorf("Ошибка получения постов стены: %v", err)
		}
		// Если нет элементов — выходим
		if len(photos.Response.Items) == 0 {
			break OUTER_LOOP
		}

		//Создает задачи для загрузчика

		for _, item := range photos.Response.Items {
			// Проверяем дату поста ДО обработки вложений
			if flag.Date.Unix() > item.Date {
				break OUTER_LOOP // Выходим из ВСЕХ циклов
			}

			for _, attachment := range item.Attachments {
				if attachment.Photo.OrigPhoto.URL != "" {
					// обработали фото — отправили
					phototasks <- vk.PhotoTask{
						URL:        attachment.Photo.OrigPhoto.URL,
						AlbumTitle: albumTitle,
						ItemType:   attachment.Type,
						Filename: vk.FormatPhotoFilename(vk.PhotoItem{
							ID:      fmt.Sprint(attachment.Photo.ID),
							OwnerID: fmt.Sprint(attachment.Photo.OwnerID),
							Date:    attachment.Photo.Date,
							URL:     attachment.Photo.OrigPhoto.URL,
						}),
					}
					stats.AddCreated()
				} else if attachment.Video.OwnerID != 0 && attachment.Video.ID != 0 {
					<-videoRateLimiter.C
					videoURL, err := client.GetURLVideo(vk.GetURLVideoParams{
						Attachmenttype: attachment.Type,
						Ownerid:        fmt.Sprint(attachment.Video.OwnerID),
						Videoid:        fmt.Sprint(attachment.Video.ID),
					})
					if err != nil {
						fmt.Printf("Ошибка при получении ссылки на видео: %v\n", err)
					}
					if videoURL != "" {
						videotasks <- vk.PhotoTask{
							URL:        videoURL,
							AlbumTitle: albumTitle,
							ItemType:   attachment.Video.Type,
							Filename: vk.FormatPhotoFilename(vk.PhotoItem{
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

		if offset > photos.Response.Count {
			//fmt.Printf("Закончили:  %d count %d\n", len(photos.Response.Items), photos.Response.Count)
			break
		}
		offset += count
		//fmt.Printf("%s - Изменен offset на %d, количество Items %d, count = %d\n", albumTitle, offset, len(photos.Response.Items), photos.Response.Count)
	}
	return nil
}

func fetchChanel(client *vk.Client, params vk.ChanelsGetHistoryParams, phototasks chan<- vk.PhotoTask, videotasks chan<- vk.PhotoTask, stats *vk.DownloadStats) error {
	offset := 0
	count := 100
	cmid := 1

	resp, err := client.ChanelsGetById(vk.ChanelsGetByIdParams{
		ChannelIds: params.ChannelId,
	})
	if err != nil {
		return err
	}
	// Если нет элементов — выходим
	if len(resp.Response.Items) == 0 {
		return fmt.Errorf("Не смогли найти канал с id: %s\n %s", params.ChannelId, fmt.Sprint(resp))
	}
	albumTitle := resp.Response.Items[0].Chanel.Title
	if albumTitle == "" {
		return fmt.Errorf("Не смогли получить название канал с id: %s\n", params.ChannelId)
	}
	albumTitle = vk.SanitizeFilename(albumTitle)

	var videoRateLimiter = time.NewTicker(333 * time.Millisecond)

	// в цикле:

	for {
		params.Offset = fmt.Sprintf("%d", offset)
		params.Count = fmt.Sprintf("%d", count)
		params.StartCmdId = cmid

		photos, err := client.ChanelsGetHistory(params)
		if err != nil {
			return err
		}
		// Если нет элементов — выходим
		if len(photos.Response.Items) == 0 {
			fmt.Printf("Элементов нет или закончились: %d\n", len(photos.Response.Items))
			break
		}

		//Создает задачи для загрузчика

		for _, item := range photos.Response.Items {
			for _, attachment := range item.Attachments {
				if attachment.Photo.OrigPhoto.URL != "" {
					// обработали фото — отправили
					phototasks <- vk.PhotoTask{
						URL:        attachment.Photo.OrigPhoto.URL,
						AlbumTitle: "Chanel " + albumTitle,
						ItemType:   attachment.Type,
						Filename: vk.FormatPhotoFilename(vk.PhotoItem{
							ID:      fmt.Sprint(attachment.Photo.ID),
							OwnerID: fmt.Sprint(attachment.Photo.OwnerID),
							Date:    attachment.Photo.Date,
							URL:     attachment.Photo.OrigPhoto.URL,
						}),
					}
					atomic.AddInt64(&stats.Created, 1)
					cmid = item.Cmid
				} else if attachment.Video.OwnerID != 0 && attachment.Video.ID != 0 {
					<-videoRateLimiter.C
					videoURL, err := client.GetURLVideo(vk.GetURLVideoParams{
						Attachmenttype: attachment.Type,
						Ownerid:        fmt.Sprint(attachment.Video.OwnerID),
						Videoid:        fmt.Sprint(attachment.Video.ID),
					})
					if err != nil {
						fmt.Printf("Ошибка при получении ссылки на видео: %v\n", err)
					}
					if videoURL != "" {
						videotasks <- vk.PhotoTask{
							URL:        videoURL,
							AlbumTitle: "Chanel " + albumTitle,
							ItemType:   attachment.Video.Type,
							Filename: vk.FormatPhotoFilename(vk.PhotoItem{
								ID:      fmt.Sprint(attachment.Video.ID),
								OwnerID: fmt.Sprint(attachment.Video.OwnerID),
								Date:    attachment.Video.Date,
								URL:     videoURL,
							}),
						}
						atomic.AddInt64(&stats.Created, 1)
						cmid = item.Cmid
					} else {
						fmt.Printf("Видео пропущено: нет URL\n")
					}
				}
			}
		}

		if offset > photos.Response.Count {
			break
		}
		offset += count
	}
	return nil
}
