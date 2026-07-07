package parser

import (
	"encoding/xml"
	"fmt"
	"io"
	"megobot/bot"
	"megobot/models"
	"megobot/storage"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var messageMap map[string]string

func cleanMessages(description string) string {
	cleaner := regexp.MustCompile(`<[^>]*>|https?://\S+|#\S+`)
	result := cleaner.ReplaceAllString(description, "")
	return result

}

func TgParsing(db *pgxpool.Pool, counter *int) {

	for _, v := range storage.ChannelsMap {
		if v.Score > 0 {
			fmt.Println("ОЧКИ КАНАЛОВ", v.Channel_name, v.Score)
			v.Score--
			storage.ChannelsMap[v.Channel_name] = v
		} else {
			data, err := http.Get("http://localhost:1200/telegram/channel/" + v.Channel_name)
			if err != nil {
				fmt.Println("ОШИБКА ПРИ ПАРСИНГЕ", err)
			}
			*counter++
			var r models.RSS
			body, _ := io.ReadAll(data.Body)
			xml.Unmarshal(body, &r)

			layout := "Mon, 02 Jan 2006 15:04:05 GMT"

			// Подумать про проверку если будет PubTIme=nil
			t1, err := time.Parse(layout, r.Channel.Items[0].Pubdate)
			if err != nil {
				fmt.Println("ОШИБКА ПРИ РАБОТЕ СО ВРЕМЕНЕМ ", err)
			}
			t2, _ := time.Parse(layout, r.Channel.Items[1].Pubdate)

			minutes := int(t1.Sub(t2).Abs().Minutes())

			if minutes >= 100 {
				fmt.Println("спим нахуй", minutes, v.Channel_name)
				v.Score = 10
				storage.ChannelsMap[v.Channel_name] = v

			} else if minutes >= 30 {
				// 30+ минут
				v.Score = 3
				storage.ChannelsMap[v.Channel_name] = v

			} else if minutes >= 20 {

				// 20-30 минут
				v.Score = 2
				storage.ChannelsMap[v.Channel_name] = v

			} else if minutes >= 10 {
				// 10-20 минут
				v.Score = 1
				storage.ChannelsMap[v.Channel_name] = v

			}
			// fmt.Println("ПОСЛЕДНИЕ СООБЩЕНИЕ", r.Channel.Items[0].Pubdate)
			// fmt.Println("ВТОРОЕ СООБЩЕНИЕ", r.Channel.Items[1].Pubdate)
			// fmt.Println("ОЧКИ АДАПТИВНОСТИ ТГ КАНАЛА", "У КАНАЛА:", v.Channel_name, v.Score, "ОЧКОВ")

			messageMap = make(map[string]string)

			for _, RssItem := range r.Channel.Items {
				if _, found := storage.TrashMap[RssItem.Link]; !found {
					result := cleanMessages(RssItem.Description)
					messageMap[RssItem.Link] = result

				}
			}

			for message_id, message := range messageMap {

				for _, word := range storage.WordsMap {
					if strings.Contains(strings.ToLower(message), strings.ToLower(word.Word)) { //ПОИСК ЮЗЕРА/РОВ У КОТОРОГО ЕСТЬ НАЙДЕННОЕ СЛОВО  + проыерка если у них есть каналы

						rows, err := db.Query(storage.Ctx, "select channel_name , w.user_id from user_word w INNER JOIN users u ON w.user_id = u.id INNER JOIN user_channel c ON  u.id = c.user_id WHERE w.word =$1 AND c.channel_name = $2", word.Word, v.Channel_name)
						if err != nil {
							fmt.Println("ОШИБКА ПРИ", err)
						}
						var c models.Channel

						for rows.Next() {
							err = rows.Scan(&c.Channel_name, &c.User_id)
							http.Get("https://api.telegram.org/bot" + bot.Token + "/sendMessage?chat_id=" + strconv.Itoa(c.User_id) + "&text=" + message_id + " Слово которое было найдено: " + word.Word)
							// fmt.Println("Cообщение", message, "отослано юзеру:", c.User_id)
							storage.TrashMap[message_id] = message
							_, err := db.Exec(storage.Ctx, "INSERT into trash_messages(message_id,message_text) values($1,$2)", message_id, message)
							if err != nil {
								fmt.Println("ОШИБКА ПРИ ЗАПИСИ В БД В ТРЭШ", err)
							}
						}

					}

				}
			}
			time.Sleep(4 * time.Second)
		}

	}
}
