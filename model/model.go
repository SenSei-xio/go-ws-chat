package model

import "time"

// User 是用户模型。
// 注意：字段必须大写开头 —— Go 的导出规则只认大写拉丁字母，
// 小写字段在别的包里读不到（会报 cannot refer to unexported field）。
type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"` // bcrypt 哈希，绝不序列化出去
	CreatedAt time.Time `json:"created_at"`
}

// Message 是一条聊天消息。
type Message struct {
	ID       int64     `json:"id"`
	From     string    `json:"from"`
	Content  string    `json:"content"`
	SendTime time.Time `json:"send_time"`
}
