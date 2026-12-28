package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"remote-debug-platform/middleware"
	"remote-debug-platform/models"
)

func TestDashboardShowsPortNumberAndDeviceCount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if err := models.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(models.CloseDB)
	user, err := models.CreateUser("alice", "hash", "")
	if err != nil {
		t.Fatal(err)
	}
	port, err := models.CreatePort(user.ID, 10007, "autojs", 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"online-1", "online-2", "offline-1"} {
		device, err := models.CreateOrUpdateDevice(user.ID, port.ID, id, id, &models.DeviceInfo{})
		if err != nil {
			t.Fatal(err)
		}
		if id == "offline-1" {
			if err := device.SetOffline(); err != nil {
				t.Fatal(err)
			}
		}
	}

	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set(middleware.ContextUserIDKey, user.ID) })
	r.GET("/dashboard", GetDashboard)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dashboard", nil))

	var body struct {
		Data struct {
			Ports []struct {
				DeviceCount int `json:"device_count"`
			}
			OnlineDevices []struct {
				Port int
			} `json:"online_devices"`
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Data.Ports) != 1 || body.Data.Ports[0].DeviceCount != 2 {
		t.Errorf("ports = %+v, want one port with 2 online devices", body.Data.Ports)
	}
	if len(body.Data.OnlineDevices) != 2 || body.Data.OnlineDevices[0].Port != 10007 {
		t.Errorf("online devices = %+v, want 2 on port 10007", body.Data.OnlineDevices)
	}
}
