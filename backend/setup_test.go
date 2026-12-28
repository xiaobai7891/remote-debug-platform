package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"remote-debug-platform/config"
	"remote-debug-platform/models"
	"remote-debug-platform/utils"
)

func openTestDB(t *testing.T) {
	t.Helper()
	if err := models.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(models.CloseDB)
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestInitJWTSecret(t *testing.T) {
	openTestDB(t)
	resolve := func(secret string) string {
		cfg := &config.Config{JWT: config.JWTConfig{Secret: secret}}
		if err := initJWTSecret(cfg); err != nil {
			t.Fatal(err)
		}
		return cfg.JWT.Secret
	}

	generated := resolve("")
	if len(generated) < 32 {
		t.Fatalf("generated secret too short: %q", generated)
	}
	for _, public := range []string{"", "your-secret-key-change-in-production", "remote-debug-secret-key-2024"} {
		if got := resolve(public); got != generated {
			t.Errorf("secret %q resolved to %q, want the stored random secret", public, got)
		}
	}
	if got := resolve("my-own-secret"); got != "my-own-secret" {
		t.Errorf("configured secret was replaced with %q", got)
	}
}

func TestInitAdminGeneratesPasswordInsteadOfPublicDefault(t *testing.T) {
	for _, configured := range []string{"", "admin123"} {
		t.Run("configured="+configured, func(t *testing.T) {
			openTestDB(t)
			logs := captureLog(t)
			cfg := &config.Config{Admin: config.AdminConfig{Username: "admin", Password: configured}}
			if err := initAdmin(cfg); err != nil {
				t.Fatal(err)
			}

			match := regexp.MustCompile(`初始密码: (\S+)（`).FindStringSubmatch(logs.String())
			if match == nil {
				t.Fatalf("generated password not shown in log: %s", logs)
			}
			admin, err := models.GetUserByUsername("admin")
			if err != nil {
				t.Fatal(err)
			}
			if admin.Role != "admin" || !utils.CheckPassword(match[1], admin.Password) {
				t.Error("cannot log in as admin with the password from the log")
			}
			if utils.CheckPassword("admin123", admin.Password) || utils.CheckPassword("", admin.Password) {
				t.Error("admin was created with a public password")
			}
		})
	}
}

func TestInitAdminKeepsConfiguredPasswordOutOfLog(t *testing.T) {
	openTestDB(t)
	logs := captureLog(t)
	cfg := &config.Config{Admin: config.AdminConfig{Username: "admin", Password: "S3cret-value"}}
	if err := initAdmin(cfg); err != nil {
		t.Fatal(err)
	}
	admin, err := models.GetUserByUsername("admin")
	if err != nil {
		t.Fatal(err)
	}
	if !utils.CheckPassword("S3cret-value", admin.Password) {
		t.Error("configured password was not used")
	}
	if strings.Contains(logs.String(), "S3cret-value") {
		t.Error("configured password was written to the log")
	}
}

func TestInitAdminWarnsWhenExistingAdminUsesPublicPassword(t *testing.T) {
	openTestDB(t)
	hash, err := utils.HashPassword("admin123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := models.CreateUser("admin", hash, ""); err != nil {
		t.Fatal(err)
	}
	logs := captureLog(t)
	if err := initAdmin(&config.Config{Admin: config.AdminConfig{Username: "admin"}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "公开的默认密码") {
		t.Errorf("no warning logged: %s", logs)
	}
}

func TestServeFrontend(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("INDEX"), 0644)
	os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("APPJS"), 0644)

	r := gin.New()
	r.GET("/api/ping", func(c *gin.Context) { c.String(http.StatusOK, "PONG") })
	serveFrontend(r, dir)

	tests := []struct {
		path string
		code int
		body string
	}{
		{"/", 200, "INDEX"},
		{"/admin/users", 200, "INDEX"},
		{"/assets/app.js", 200, "APPJS"},
		{"/assets/missing.js", 404, "资源不存在"},
		{"/api/ping", 200, "PONG"},
		{"/api/missing", 404, "资源不存在"},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if w.Code != tt.code || !strings.Contains(w.Body.String(), tt.body) {
			t.Errorf("GET %s = %d %q, want %d %q", tt.path, w.Code, w.Body.String(), tt.code, tt.body)
		}
	}
}
