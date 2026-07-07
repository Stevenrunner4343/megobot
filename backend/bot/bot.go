package bot

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"megobot/models"
	"megobot/storage"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var offset = []int{0}

var Token string = os.Getenv("BOT_TOKEN")

func GetTgData(db *pgxpool.Pool) {
	getData, err := http.Get("https://api.telegram.org/bot" + Token + "/getUpdates")
	if err != nil {
		fmt.Println("ошибка при запросе к боту", err)

	}
	defer getData.Body.Close()

	var j models.JsonData
	json.NewDecoder(getData.Body).Decode(&j)

	for i := range j.Result {
		Id := strconv.Itoa(j.Result[i].Message.Chat.Id)

		if j.Result[i].Update_id > offset[len(offset)-1] {
			offset = append(offset, j.Result[i].Update_id)

			if j.Result[i].Message.Text == "/start" { //СТАРТ
				info := "📌 КАК РАБОТАТЬ С БОТОМ\n\n" +
					"Бот автоматически проверяет ваши каналы\n" +
					"и присылает сообщения, в которых есть\n" +
					"ваши ключевые слова!\n\n" +
					"✅ Добавить канал:\n/channel durov\n(без @, обязательно пробел)\n\n" +
					"✅ Добавить слово:\n/word привет\n\n" +
					"🗑 Удалить канал:\n/delchan durov\n\n" +
					"🗑 Удалить слово:\n/delword привет\n\n" +
					"📋 Мои каналы: /mychannels\n" +
					"📋 Мои слова: /mywords\n\n" +
					"⚡️ Лимиты:\n• Максимум 5 каналов\n• Максимум 10 слов"
				http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text=" + url.QueryEscape(info))
				if _, found := storage.UsersMap[j.Result[i].Message.Chat.Id]; !found {
					_, err := db.Exec(storage.Ctx, "insert into users(id, first_name, username) values($1, $2, $3)", j.Result[i].Message.Chat.Id, j.Result[i].Message.From.First_name, j.Result[i].Message.Chat.Username)
					fmt.Print("Этот ЮЗЕР Ужне есть! ")
					if err != nil {
						fmt.Println("ошибка при записи нового юзера", err)
					}
					storage.UsersMap[j.Result[i].Message.Chat.Id] = models.User{Id: j.Result[i].Message.Chat.Id, First_name: j.Result[i].Message.From.First_name, Username: j.Result[i].Message.Chat.Username}
				}

			}

			if strings.Contains(j.Result[i].Message.Text, "/channel ") { //КАНАЛ
				// очень важно именно искать "/channel " именно с пробелом!!! после /channel а то split выдает панику!
				parts := strings.Split(j.Result[i].Message.Text, " ")

				data, err := http.Get("https://api.telegram.org/bot" + Token + "/getChat?chat_id=@" + parts[1])
				if err != nil {
					fmt.Println("ОШИБКА ПРИ ПРОВЕРКИ НА СУЩЕВСТОВАНИИ КАНАЛА", err)
				}
				var g models.GetChat
				json.NewDecoder(data.Body).Decode(&g)

				if g.Ok == true {
					if g.Result.Type == "channel" {
						if g.Result.Username != "" {

							rows, err := db.Query(storage.Ctx, "select channel_name from user_channel where user_id=$1", Id)
							if err != nil {
								fmt.Println("ОШИБКА ПРИ ПРОВЕРКЕ КОЛИЧЕСТВА КНАЛОВ", err)
							}
							defer rows.Close()
							channelNum := 0
							for rows.Next() {
								channelNum++
							}

							if channelNum < 5 { //можно добавить что бы он не мог один и тот же канал добавить 2 раза но это его право
								db.Exec(storage.Ctx, "insert into user_channel(channel_name, user_id) values ($1, $2)", parts[1], j.Result[i].Message.Chat.Id)
								http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text=Канал: " + parts[1] + " Добавлен в ваш список")

								if _, found := storage.ChannelsMap[parts[1]]; !found { //проверка для ПАРСЕРА, есть ли такой канал уже в БД
									_, err := db.Exec(storage.Ctx, "insert into channels(channel_name, user_id) values ($1, $2)", parts[1], j.Result[i].Message.Chat.Id)

									storage.ChannelsMap[parts[1]] = models.Channel{Channel_name: parts[1], User_id: j.Result[i].Message.Chat.Id, Score: 0}
									fmt.Println("КАНАЛА НЕТ, ДОБАВЛЯЕМ!!")
									if err != nil {
										fmt.Println(err)
									}
								} else {
									fmt.Println("КАНАЛ УЖЕ ЕСТЬ НЕ ДОБАВЛЯЕМ")
								}

							} else {
								http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Привышен Лимит! Более 5ти каналов ")
							}

						} else {
							http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Ошибка при добавлении канала, канал не имеет общего доступа ")
						}
					} else {

						http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Ошибка при добавлении канала, Не являет публичным каналом! ")
					}
				} else {
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Ошибка при добавлении канала, такого канала не существует проверьте написание ")

				}

			}
			if j.Result[i].Message.Text == "/mychannels" { //ВСЕ КАНАЛЫ ЮЗЕРА
				rows, err := db.Query(storage.Ctx, "select channel_name from user_channel where user_id = $1", Id)
				if err != nil {
					fmt.Println(err, "ЗАППРОС СПИСОК КНАЛОВ")
				}
				defer rows.Close()
				var c string
				for rows.Next() {
					rows.Scan(&c)
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text=" + c)

				}

			}
			if strings.Contains(j.Result[i].Message.Text, "/delchan ") { //УДАЛИТЬ КАНАЛ
				parts := strings.Split(j.Result[i].Message.Text, " ")
				var channelCheck string
				err = db.QueryRow(storage.Ctx, "select channel_name from user_channel where user_id =$1 and channel_name= $2 ", Id, parts[1]).Scan(&channelCheck)
				if errors.Is(err, sql.ErrNoRows) {
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Такого канала нет в вашем списке проверьте написание ")

				} else {
					_, err = db.Exec(storage.Ctx, "delete from user_channel where channel_name =$1 and user_id=$2", parts[1], Id)
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= канал: " + parts[1] + " удален из вашего списка")
					if err != nil {
						fmt.Println("ОШИБКА ПРИ УДАЛЕНИИ КАНАЛА", err)
					}

					err = db.QueryRow(storage.Ctx, "select channel_name from user_channel where channel_name =$1", parts[1]).Scan(&channelCheck)
					if errors.Is(err, sql.ErrNoRows) {
						db.Exec(storage.Ctx, "delete from channels where channel_name =$1", parts[1])
						delete(storage.ChannelsMap, parts[1])

					} else if err != nil {
						fmt.Println("ОШИБКА ПРИ УДАЛЕНИИ КАНАЛА ИЗ ПАРСЕРА ", err)
					}
				}

			}
			if strings.Contains(j.Result[i].Message.Text, "/word ") { //СЛОВО
				parts := strings.Split(j.Result[i].Message.Text, " ")
				rows, err := db.Query(storage.Ctx, "select word from user_word where user_id= $1", Id)
				if err != nil {
					fmt.Println("ОШИБКА ПРИ ПРОВЕРКЕ КОЛИЧЕСТВА CЛОВ", err)
				}
				defer rows.Close()
				wordsNum := 0
				for rows.Next() {
					wordsNum++
				}
				if wordsNum < 10 {
					db.Exec(storage.Ctx, "insert into user_word(word, user_id) values ($1, $2)", strings.ToLower(parts[1]), j.Result[i].Message.Chat.Id)
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Слово " + parts[1] + " добавлено в ваш список")

					if _, found := storage.WordsMap[parts[1]]; !found { //проверка Для ПАРСЕРА есть ли такое слова уже в БД
						_, err := db.Exec(storage.Ctx, "insert into words(word, user_id) values ($1, $2)", parts[1], j.Result[i].Message.Chat.Id)
						if err != nil {
							fmt.Println("Ошибка при записи в бд", err)
						}
						storage.WordsMap[parts[1]] = models.Word{Word: parts[1], User_id: j.Result[i].Message.Chat.Id}
					}
				} else {
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Ошибка при добавлении слова:" + parts[1] + " Привышен лимит в 10ть слов")
				}
			}
			if j.Result[i].Message.Text == "/mywords" { //ВСЕ СЛОВА ЮЗЕРА
				rows, err := db.Query(storage.Ctx, "select word from user_word where user_id =$1", Id)
				if err != nil {
					fmt.Println(err, "ЗАПРОС СПИСОК СЛОВ")
				}
				defer rows.Close()

				var w string
				for rows.Next() {
					rows.Scan(&w)
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text=" + w)
				}
			}

			if strings.Contains(j.Result[i].Message.Text, "/delword ") { //УДАЛИТЬ СЛОВО
				parts := strings.Split(j.Result[i].Message.Text, " ")
				var checkWord string
				err := db.QueryRow(storage.Ctx, "select word from user_word where user_id=$1 and word=$2", Id, parts[1]).Scan(&checkWord)
				if errors.Is(err, sql.ErrNoRows) {
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= Такого слова нет в вашем списке проверьте написание ")

				} else {
					_, err := db.Exec(storage.Ctx, "delete from user_word where user_id=$1 and word= $2", Id, parts[1])
					http.Get("https://api.telegram.org/bot" + Token + "/sendMessage?chat_id=" + Id + "&text= слово: " + parts[1] + " удалено из вашего списка")
					if err != nil {
						fmt.Println("ОШИБКА ПРИ УДАЛЕНИИ СЛОВА У ЮЗЕРА", err)
					}

					err = db.QueryRow(storage.Ctx, "select word from user_word where word=$1", parts[1]).Scan(&checkWord)

					if errors.Is(err, sql.ErrNoRows) {
						db.Exec(storage.Ctx, "delete from words where word=$1", parts[1])
						delete(storage.WordsMap, parts[1])
					} else if err != nil {
						fmt.Println("ОШИБКА ПРИ УДАЛЕНИИ ИЗ ПАРСЕРА ", err)
					}

				}
			}

		}

	}

	if len(offset) >= 100 {
		offset = nil
		offset = append(offset, j.Result[len(j.Result)-1].Update_id)
		fmt.Println("ОФФСЕТ ОЧИЩЕН ПОСЛЕДНИЙ номер", offset)
	}
}
