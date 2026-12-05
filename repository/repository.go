package repository

import (
	"sync"

	"github.com/coder/websocket"
)

type ConnTable struct {
	Mu   sync.RWMutex
	Data map[*websocket.Conn]bool
}

func NewConnTable() *ConnTable {
	return &ConnTable{Data: make(map[*websocket.Conn]bool)}
}
func (t *ConnTable) Add(c *websocket.Conn) {
	t.Mu.Lock()
	defer t.Mu.Unlock()
	t.Data[c] = true
}
func (t *ConnTable) Remove(c *websocket.Conn) {
	t.Mu.Lock()
	defer t.Mu.Unlock()
	delete(t.Data, c)
}

func (t *ConnTable) Snapshot() map[*websocket.Conn]bool {
	t.Mu.RLock()
	defer t.Mu.RUnlock()
	结果 := make(map[*websocket.Conn]bool, len(t.Data))
	for k, v := range t.Data {
		结果[k] = v
	}
	return 结果
}

func (t *ConnTable) Count() int {
	t.Mu.RLock()
	defer t.Mu.RUnlock()
	return len(t.Data)
}
