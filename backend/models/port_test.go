package models

import (
	"path/filepath"
	"testing"
	"time"
)

func newTestPort(t *testing.T) *Port {
	t.Helper()
	if err := InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(CloseDB)
	user, err := CreateUser("alice", "hash", "")
	if err != nil {
		t.Fatal(err)
	}
	port, err := CreatePort(user.ID, 12345, "autojs", 30)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func TestDeletePortWithDeviceLogs(t *testing.T) {
	port := newTestPort(t)
	device, err := CreateOrUpdateDevice(port.UserID, port.ID, "dev-1", "Pixel", &DeviceInfo{})
	if err != nil {
		t.Fatal(err)
	}
	if err := AddDeviceLog(device.ID, "info", "设备上线"); err != nil {
		t.Fatal(err)
	}

	if err := port.Delete(); err != nil {
		t.Fatalf("Delete() = %v", err)
	}
	if used, _ := IsPortUsed(port.Port); used {
		t.Error("port still exists after Delete()")
	}
	if logs, _ := GetDeviceLogs(device.ID, 10); len(logs) != 0 {
		t.Errorf("device logs left behind: %d", len(logs))
	}
}

func TestSimultaneousConnectionsRegisterDeviceOnce(t *testing.T) {
	port := newTestPort(t)
	const n = 20
	ids := make(chan int64, n)
	for i := 0; i < n; i++ {
		go func() {
			device, err := CreateOrUpdateDevice(port.UserID, port.ID, "dev-1", "Pixel", &DeviceInfo{})
			if err != nil {
				t.Error(err)
				ids <- 0
				return
			}
			ids <- device.ID
		}()
	}
	first := <-ids
	for i := 1; i < n; i++ {
		if id := <-ids; id != first {
			t.Errorf("got device id %d and %d for the same device", first, id)
		}
	}
	if devices, _ := GetPortDevices(port.ID); len(devices) != 1 {
		t.Errorf("registered %d devices, want 1", len(devices))
	}
}

func TestGetExpiredPorts(t *testing.T) {
	east := time.FixedZone("UTC+8", 8*3600)
	west := time.FixedZone("UTC-8", -8*3600)
	tests := []struct {
		name     string
		expireAt time.Time
		want     int
	}{
		{"expired a minute ago, UTC+8", time.Now().Add(-time.Minute).In(east), 1},
		{"expired a minute ago, UTC-8", time.Now().Add(-time.Minute).In(west), 1},
		{"expires in an hour, UTC+8", time.Now().Add(time.Hour).In(east), 0},
		{"expires in an hour, UTC-8", time.Now().Add(time.Hour).In(west), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port := newTestPort(t)
			port.ExpireAt = tt.expireAt
			if err := port.Update(); err != nil {
				t.Fatal(err)
			}
			ports, err := GetExpiredPorts()
			if err != nil {
				t.Fatal(err)
			}
			if len(ports) != tt.want {
				t.Errorf("got %d expired ports, want %d", len(ports), tt.want)
			}
		})
	}
}
