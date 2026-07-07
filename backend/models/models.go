package models

type JsonData struct {
	Ok     bool `json:"ok"`
	Result []struct {
		Update_id int `json:"update_id"`
		Message   struct {
			Message_id int `json:"message_id"`
			From       struct {
				Id         int    `json:"id"`
				Is_bot     bool   `json:"is_bot"`
				First_name string `json:"first_name"`
				Last_name  string `json:"last_name"`
				Username   string `json:"username"`
			} `json:"from"`
			Chat struct {
				Id         int    `json:"id"`
				First_name string `json:"first_name"`
				Last_name  string `json:"last_name"`
				Username   string `json:"username"`
			}
			Date int    `json:"date"`
			Text string `json:"text"`
		} `json:"message"`
	} `json:"result"`
}

type RSS struct {
	Channel struct {
		Items []struct {
			Description string `xml:"description"`
			Link        string `xml:"link"`
			Pubdate     string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

type GetChat struct {
	Ok     bool `json:"ok"`
	Result struct {
		Type     string `json:"type"`
		Username string `json:"username"`
	} `json:"result"`
}

type User struct {
	Id         int
	First_name string
	Username   string
}

type Word struct {
	Word    string
	User_id int
}
type Channel struct {
	Channel_name string
	User_id      int
	Score        int
}
