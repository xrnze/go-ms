package db

import (
	"database/sql"
	"sync"
)

type Router struct {
	Master *sql.DB
	Slaves []*sql.DB
	mu     sync.Mutex
	next   int
}

func New(master *sql.DB, slaves []*sql.DB) *Router {
	return &Router{Master: master, Slaves: slaves}
}

func (r *Router) Write() *sql.DB {
	return r.Master
}

func (r *Router) Read() *sql.DB {
	r.mu.Lock()
	defer r.mu.Unlock()
	db := r.Slaves[r.next]
	r.next = (r.next + 1) % len(r.Slaves)
	return db
}
