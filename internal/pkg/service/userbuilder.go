package service

import (
	"fmt"
	"net"
	"sync"
)

type UserAuthenticator struct {
	users map[string]int // password (uuid) -> uid
	mu    sync.RWMutex
}

func NewUserAuthenticator() *UserAuthenticator {
	return &UserAuthenticator{
		users: make(map[string]int),
	}
}

func (a *UserAuthenticator) Authenticate(addr net.Addr, auth string, tx uint64) (bool, string) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	uid, ok := a.users[auth]
	if ok {
		// Return true and the user identifier (string representation of UID)
		return true, fmt.Sprintf("%d", uid)
	}
	return false, ""
}

func (a *UserAuthenticator) UpdateUsers(userMap map[string]int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.users = userMap
}
