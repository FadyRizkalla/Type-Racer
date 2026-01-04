package main

import (
	"sync"
)

type Player struct {
	Name string `json:"name"`
}

type Room struct {
	ID      string             `json:"id"`
	Text    string             `json:"text"`
	Players map[string]*Player `json:"players"`
}

// In-memory storage: roomId -> *Room
var (
	rooms   = map[string]*Room{}
	roomsMu sync.Mutex
)
