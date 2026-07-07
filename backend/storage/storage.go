package storage

import (
	"context"
	"fmt"
	"megobot/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Ctx = context.Background()

var UsersMap = make(map[int]models.User)
var WordsMap = make(map[string]models.Word)
var ChannelsMap = make(map[string]models.Channel)
var TrashMap = make(map[string]string)

func GetUsers(db *pgxpool.Pool) {
	rows, err := db.Query(Ctx, "select * from users")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rows.Close()
	var u models.User
	for rows.Next() {
		rows.Scan(&u.Id, &u.First_name, &u.Username)

		UsersMap[u.Id] = u

	}
	fmt.Println("СПИСОК ЮЗЕРОВ", UsersMap)
}

func GetChannels(db *pgxpool.Pool) {
	rows, err := db.Query(Ctx, "select channel_name, user_id from channels")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rows.Close()
	var c models.Channel
	for rows.Next() {
		rows.Scan(&c.Channel_name, &c.User_id)
		ChannelsMap[c.Channel_name] = c

	}
	fmt.Println("КАНАЛЫ", ChannelsMap)

}

func GetWords(db *pgxpool.Pool) {
	rows, err := db.Query(Ctx, "select word, user_id from words")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rows.Close()
	defer rows.Close()
	var w models.Word
	for rows.Next() {
		rows.Scan(&w.Word, &w.User_id)
		WordsMap[w.Word] = w

	}
	fmt.Println("СЛОВА", WordsMap)

}

func GetTrash(db *pgxpool.Pool) {
	rows, err := db.Query(Ctx, "select message_id, message_text from trash_messages")
	if err != nil {
		fmt.Println("ОШИБКА ПРИ", err)
		return
	}
	var id string
	var text string
	for rows.Next() {
		rows.Scan(&id, &text)
		TrashMap[id] = text
	}
	fmt.Println("ТРЕШ", len(TrashMap))

}
