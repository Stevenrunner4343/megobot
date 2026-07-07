package main

import (
	"fmt"
	"os"
	"time"

	"megobot/bot"
	"megobot/storage"

	_ "github.com/jackc/pgx/v5" // pgx
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	connection := fmt.Sprintf("host=postgres port=5432 user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"))

	db, err := pgxpool.New(storage.Ctx, connection)
	if err != nil {
		fmt.Println("ОШИБКА ПРИ ПОДКЛЮЧЕНИИ К БД", err)
		os.Exit(1)
	}

	storage.GetUsers(db)
	storage.GetChannels(db)
	storage.GetWords(db)
	storage.GetTrash(db)

	// var parseCount int = 0

	// var i = 0

	for {
		bot.GetTgData(db)
		time.Sleep(1 * time.Second)
	}
	// 	if i == 10 {
	// 		fmt.Println("БЫЛО СДЕЛАНО 10 ЦИКЛОВ")
	// 		i = 0
	// 		if parseCount >= 500 {

	// 			http.Get("https://api.telegram.org/bot" + token + "/sendMessage?chat_id=318146958&text= СТОП-КРАН СРАБОТАЛ БОЛЕЕ 500 запросов")
	// 			time.Sleep(1 * time.Minute)
	// 			parseCount = 0

	// 		}
	// else {
	// 			parser.TgParsing(db, &parseCount)
	// 			fmt.Println("СТОП-КРАН СЧЕТЧИК", parseCount)
	// 			parseCount = 0
	// 		}

	// 	} else {
	// 		i++
	// 	}
	// }

	// for {
	// 	fmt.Println("Работает!")

	// 	time.Sleep(10 * time.Second)
	// }

}

// АДАПТИВНОСТЬ УЖЕ ВЕРСИЯ 2 РЕСТАЛИНГ

/* То есть логика  он ждет N запрсов к тгБОту и потом делает
запросы ко всем каналам если запросов слишком много хуярим стоп кран
и отсекаем часть запросов а так же отправляем  мне сообщение о перегрузке
но надо сначала понять сколько запросов это много! пока пусть будет 500

и потом  можно приурочить это к переключению IP на пример или типо того!
*/
