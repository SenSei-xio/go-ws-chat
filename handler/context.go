package handler

import "context"

type ctxKey int

const userKey ctxKey = 1

type userInfo struct {
	ID   int64
	Name string
}

func withUser(ctx context.Context, id int64, name string) context.Context {
	return context.WithValue(ctx, userKey, userInfo{ID: id, Name: name})
}

// CurrentUser 从 context 取当前用户。中间件没跑过就返回 false。
func CurrentUser(ctx context.Context) (userInfo, bool) {
	u, ok := ctx.Value(userKey).(userInfo)
	return u, ok
}
