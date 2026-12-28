package handlers

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"remote-debug-platform/middleware"
	"remote-debug-platform/models"
	"remote-debug-platform/services"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// renew 以余额 100 的用户续费一个指定状态的端口 7 天，返回续费后的端口和余额
func renew(t *testing.T, status string) (*models.Port, float64) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if err := models.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(models.CloseDB)

	user, err := models.CreateUser("alice", "hash", "")
	if err != nil {
		t.Fatal(err)
	}
	user.Balance = 100
	if err := user.Update(); err != nil {
		t.Fatal(err)
	}
	port, err := models.CreatePort(user.ID, freePort(t), "autojs", 1)
	if err != nil {
		t.Fatal(err)
	}
	port.Status = status
	port.ExpireAt = time.Now().Add(-48 * time.Hour)
	if err := port.Update(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { services.GetPortManager().StopPortListener(port.Port) })

	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set(middleware.ContextUserIDKey, user.ID) })
	r.POST("/ports/:id/renew", RenewPort)
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/ports/%d/renew", port.ID), strings.NewReader(`{"days":7}`))
	r.ServeHTTP(httptest.NewRecorder(), req)

	port, err = models.GetPortByID(port.ID)
	if err != nil {
		t.Fatal(err)
	}
	user, err = models.GetUserByID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return port, user.Balance
}

func TestRenewExpiredPortListensAgain(t *testing.T) {
	port, balance := renew(t, "expired")
	if port.Status != "active" || balance != 93 {
		t.Fatalf("status=%s balance=%v, want active and 93", port.Status, balance)
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port.Port), time.Second)
	if err != nil {
		t.Fatalf("renewed port is not listening: %v", err)
	}
	conn.Close()
}

func TestRenewDisabledPortIsRejectedWithoutCharge(t *testing.T) {
	port, balance := renew(t, "disabled")
	if port.Status != "disabled" || balance != 100 {
		t.Errorf("status=%s balance=%v, want disabled and 100", port.Status, balance)
	}
}
