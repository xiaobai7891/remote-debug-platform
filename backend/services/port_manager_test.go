package services

import (
	"fmt"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"remote-debug-platform/models"
)

func startTestPort(t *testing.T) (*PortManager, *models.Port) {
	t.Helper()
	if err := models.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(models.CloseDB)

	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	number := l.Addr().(*net.TCPAddr).Port
	l.Close()

	user, err := models.CreateUser("alice", "hash", "")
	if err != nil {
		t.Fatal(err)
	}
	port, err := models.CreatePort(user.ID, number, "autojs", 1)
	if err != nil {
		t.Fatal(err)
	}
	pm := &PortManager{
		usedPorts:   make(map[int]bool),
		listeners:   make(map[int]net.Listener),
		connections: make(map[int]*PortConnections),
	}
	if err := pm.StartPortListener(port); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pm.StopPortListener(port.Port) })
	return pm, port
}

// connect 以设备 dev-1 的身份连接，返回连接和认证结果类型
func connect(t *testing.T, port int, token string) (*websocket.Conn, string) {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d", port), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.WriteJSON(map[string]interface{}{
		"type": "register", "token": token, "device": map[string]string{"id": "dev-1", "name": "Pixel"},
	})
	var reply struct{ Type string }
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if err := conn.ReadJSON(&reply); err != nil {
		t.Fatal(err)
	}
	return conn, reply.Type
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func (pm *PortManager) currentConn(port int) *DeviceConnection {
	pm.mu.RLock()
	pc := pm.connections[port]
	pm.mu.RUnlock()
	pc.mu.RLock()
	defer pc.mu.RUnlock()
	return pc.devices["dev-1"]
}

func TestRegeneratedTokenTakesEffectImmediately(t *testing.T) {
	_, port := startTestPort(t)
	oldToken := port.Token

	// 与 HTTP 接口一致：重新从数据库读取端口后再换密钥
	fresh, err := models.GetPortByID(port.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := fresh.RegenerateToken(); err != nil {
		t.Fatal(err)
	}

	if _, got := connect(t, port.Port, oldToken); got != "auth_failed" {
		t.Errorf("old token: got %s, want auth_failed", got)
	}
	if _, got := connect(t, port.Port, fresh.Token); got != "auth_success" {
		t.Errorf("new token: got %s, want auth_success", got)
	}
}

func TestReconnectedDeviceStaysOnlineWhenOldConnectionCloses(t *testing.T) {
	pm, port := startTestPort(t)

	oldConn, _ := connect(t, port.Port, port.Token)
	waitFor(t, "first connection", func() bool { return pm.currentConn(port.Port) != nil })
	first := pm.currentConn(port.Port)

	connect(t, port.Port, port.Token)
	waitFor(t, "second connection", func() bool { return pm.currentConn(port.Port) != first })

	oldConn.Close()
	time.Sleep(300 * time.Millisecond)

	if err := pm.SendToDevice(port.Port, "dev-1", map[string]string{"type": "exec"}); err != nil {
		t.Errorf("SendToDevice() = %v", err)
	}
	if online, _ := models.GetOnlineDevices(port.ID); len(online) != 1 {
		t.Errorf("online devices = %d, want 1", len(online))
	}
}

func TestExecAndHeartbeatCanWriteConcurrently(t *testing.T) {
	const n = 500
	pm, port := startTestPort(t)
	conn, _ := connect(t, port.Port, port.Token)
	waitFor(t, "connection", func() bool { return pm.currentConn(port.Port) != nil })

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < n; i++ {
			if err := pm.SendToDevice(port.Port, "dev-1", map[string]string{"type": "exec"}); err != nil {
				t.Errorf("SendToDevice() = %v", err)
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < n; i++ {
			conn.WriteJSON(map[string]string{"type": "ping"})
		}
	}()

	conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	for i := 0; i < 2*n; i++ {
		if _, _, err := conn.ReadMessage(); err != nil {
			t.Errorf("read message %d: %v", i, err)
			break
		}
	}
	wg.Wait()
}
