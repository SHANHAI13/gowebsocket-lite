package websocket

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	c := NewClient("127.0.0.1:8080", nil, 1000)
	if c == nil {
		t.Fatal("NewClient returned nil")
	}
	if c.Addr != "127.0.0.1:8080" {
		t.Errorf("Addr = %s; want 127.0.0.1:8080", c.Addr)
	}
	if c.FirstTime != 1000 {
		t.Errorf("FirstTime = %d; want 1000", c.FirstTime)
	}
	if c.HeartbeatTime != 1000 {
		t.Errorf("HeartbeatTime should equal FirstTime on init")
	}
	if c.Send == nil {
		t.Error("Send channel should be initialized")
	}
}

func TestClientGetKey(t *testing.T) {
	c := &Client{AppID: 101, UserID: "test_user"}
	key := c.GetKey()
	expected := "101_test_user"
	if key != expected {
		t.Errorf("GetKey = %s; want %s", key, expected)
	}
}

func TestClientLogin(t *testing.T) {
	c := NewClient("127.0.0.1:8080", nil, 1000)
	c.Login(101, "alice", 2000)

	if c.AppID != 101 {
		t.Errorf("AppID = %d; want 101", c.AppID)
	}
	if c.UserID != "alice" {
		t.Errorf("UserID = %s; want alice", c.UserID)
	}
	if c.LoginTime != 2000 {
		t.Errorf("LoginTime = %d; want 2000", c.LoginTime)
	}
	// HeartbeatTime should be updated to LoginTime after login
	if c.HeartbeatTime != 2000 {
		t.Errorf("HeartbeatTime = %d; want 2000 after login", c.HeartbeatTime)
	}
}

func TestIsLogin(t *testing.T) {
	c := NewClient("127.0.0.1:8080", nil, 1000)
	if c.IsLogin() {
		t.Error("new client should not be logged in")
	}

	c.Login(101, "alice", 2000)
	if !c.IsLogin() {
		t.Error("client should be logged in after Login()")
	}
}

func TestHeartbeat(t *testing.T) {
	c := NewClient("127.0.0.1:8080", nil, 1000)
	c.Heartbeat(3000)
	if c.HeartbeatTime != 3000 {
		t.Errorf("HeartbeatTime = %d; want 3000", c.HeartbeatTime)
	}
}

func TestIsHeartbeatTimeout(t *testing.T) {
	c := NewClient("127.0.0.1:8080", nil, 1000)
	// heartbeatExpirationTime = 6 * 60 = 360 seconds

	// Just before timeout
	if c.IsHeartbeatTimeout(1000 + 360 - 1) {
		t.Error("should not timeout before expiration")
	}

	// Exactly at timeout
	if !c.IsHeartbeatTimeout(1000 + 360) {
		t.Error("should timeout at expiration boundary")
	}

	// After heartbeat update
	c.Heartbeat(5000)
	if c.IsHeartbeatTimeout(5000 + 100) {
		t.Error("should not timeout right after heartbeat")
	}
}

func TestSendMsgNilClient(t *testing.T) {
	var c *Client
	// Should not panic
	c.SendMsg([]byte("test"))
}

func TestLoginGetKey(t *testing.T) {
	l := &login{AppID: 101, UserID: "test_user"}
	if l.GetKey() != "101_test_user" {
		t.Errorf("login GetKey = %s; want 101_test_user", l.GetKey())
	}
}
