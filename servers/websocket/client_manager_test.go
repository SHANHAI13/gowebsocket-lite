package websocket

import (
	"sync"
	"testing"
)

func TestGetUserKey(t *testing.T) {
	key := GetUserKey(101, "小明")
	expected := "101_小明"
	if key != expected {
		t.Errorf("GetUserKey = %s; want %s", key, expected)
	}
}

func TestNewClientManager(t *testing.T) {
	manager := NewClientManager()
	if manager == nil {
		t.Fatal("NewClientManager returned nil")
	}
	if manager.Clients == nil {
		t.Error("Clients map not initialized")
	}
	if manager.Users == nil {
		t.Error("Users map not initialized")
	}
	if manager.Register == nil {
		t.Error("Register channel not initialized")
	}
	if manager.Login == nil {
		t.Error("Login channel not initialized")
	}
	if manager.Unregister == nil {
		t.Error("Unregister channel not initialized")
	}
	if manager.Broadcast == nil {
		t.Error("Broadcast channel not initialized")
	}
}

func TestAddAndDelClients(t *testing.T) {
	m := NewClientManager()
	c := &Client{Addr: "127.0.0.1:8080", UserID: "test_user"}

	m.AddClients(c)
	if !m.InClient(c) {
		t.Error("client should exist after AddClients")
	}
	if m.GetClientsLen() != 1 {
		t.Errorf("ClientsLen = %d; want 1", m.GetClientsLen())
	}

	m.DelClients(c)
	if m.InClient(c) {
		t.Error("client should not exist after DelClients")
	}
	if m.GetClientsLen() != 0 {
		t.Errorf("ClientsLen = %d; want 0", m.GetClientsLen())
	}
}

func TestDelClientsNonExistent(t *testing.T) {
	m := NewClientManager()
	c := &Client{Addr: "127.0.0.1:8080"}
	// Should not panic
	m.DelClients(c)
	if m.GetClientsLen() != 0 {
		t.Errorf("ClientsLen = %d; want 0", m.GetClientsLen())
	}
}

func TestAddAndDelUsers(t *testing.T) {
	m := NewClientManager()
	c := &Client{Addr: "127.0.0.1:8080", AppID: 101, UserID: "alice"}

	key := GetUserKey(c.AppID, c.UserID)
	m.AddUsers(key, c)
	if m.GetUsersLen() != 1 {
		t.Errorf("UsersLen = %d; want 1", m.GetUsersLen())
	}

	client := m.GetUserClient(101, "alice")
	if client == nil {
		t.Error("GetUserClient should return client")
	}

	result := m.DelUsers(c)
	if !result {
		t.Error("DelUsers should return true")
	}
	if m.GetUsersLen() != 0 {
		t.Errorf("UsersLen = %d; want 0", m.GetUsersLen())
	}
}

func TestDelUsersDifferentAddr(t *testing.T) {
	m := NewClientManager()
	c1 := &Client{Addr: "127.0.0.1:8080", AppID: 101, UserID: "bob"}
	c2 := &Client{Addr: "192.168.1.1:9090", AppID: 101, UserID: "bob"}

	key := GetUserKey(c1.AppID, c1.UserID)
	m.AddUsers(key, c1)

	// Try to delete with a different client (same userID but different Addr)
	result := m.DelUsers(c2)
	if result {
		t.Error("DelUsers should return false when Addr doesn't match")
	}
}

func TestGetUserList(t *testing.T) {
	m := NewClientManager()

	m.AddUsers("101_alice", &Client{Addr: "a", AppID: 101, UserID: "alice"})
	m.AddUsers("101_bob", &Client{Addr: "b", AppID: 101, UserID: "bob"})
	m.AddUsers("102_charlie", &Client{Addr: "c", AppID: 102, UserID: "charlie"})

	list101 := m.GetUserList(101)
	if len(list101) != 2 {
		t.Errorf("AppID 101 user count = %d; want 2", len(list101))
	}

	list102 := m.GetUserList(102)
	if len(list102) != 1 {
		t.Errorf("AppID 102 user count = %d; want 1", len(list102))
	}

	list999 := m.GetUserList(999)
	if len(list999) != 0 {
		t.Errorf("AppID 999 user count = %d; want 0", len(list999))
	}
}

func TestConcurrentAddClients(t *testing.T) {
	m := NewClientManager()
	var wg sync.WaitGroup
	n := 100

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			c := &Client{Addr: "127.0.0.1", UserID: "user"}
			m.AddClients(c)
		}(i)
	}
	wg.Wait()
	// No race = pass (run with -race to verify)
}

func TestGetClientsCopy(t *testing.T) {
	m := NewClientManager()
	c1 := &Client{Addr: "a"}
	c2 := &Client{Addr: "b"}
	m.AddClients(c1)
	m.AddClients(c2)

	copy := m.GetClients()
	if len(copy) != 2 {
		t.Errorf("GetClients len = %d; want 2", len(copy))
	}
}

func TestClientsRangeEarlyExit(t *testing.T) {
	m := NewClientManager()
	for i := 0; i < 5; i++ {
		m.AddClients(&Client{Addr: "addr"})
	}

	count := 0
	m.ClientsRange(func(client *Client, value bool) bool {
		count++
		return false // stop after first
	})

	if count != 1 {
		t.Errorf("ClientsRange count = %d; want 1 (early exit)", count)
	}
}

func TestGetManagerInfo(t *testing.T) {
	// Reset clientManager for test
	oldManager := clientManager
	clientManager = NewClientManager()
	defer func() { clientManager = oldManager }()

	c := &Client{Addr: "127.0.0.1:8080", AppID: 101, UserID: "test"}
	clientManager.AddClients(c)
	clientManager.AddUsers(GetUserKey(101, "test"), c)

	info := GetManagerInfo("false")
	if info["clientsLen"] != 1 {
		t.Errorf("clientsLen = %v; want 1", info["clientsLen"])
	}
	if info["usersLen"] != 1 {
		t.Errorf("usersLen = %v; want 1", info["usersLen"])
	}

	// Debug mode should include lists
	debugInfo := GetManagerInfo("true")
	if debugInfo["clients"] == nil {
		t.Error("debug info should include clients list")
	}
	if debugInfo["users"] == nil {
		t.Error("debug info should include users list")
	}
}

func TestInAppIDs(t *testing.T) {
	if !InAppIDs(101) {
		t.Error("101 should be a valid appID")
	}
	if !InAppIDs(104) {
		t.Error("104 should be a valid appID")
	}
	if InAppIDs(999) {
		t.Error("999 should not be a valid appID")
	}
}
