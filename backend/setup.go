package main

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"remote-debug-platform/config"
	"remote-debug-platform/models"
	"remote-debug-platform/utils"
)

// 仓库里公开过的示例值，任何人都知道，不能真的拿来用
const publicAdminPassword = "admin123"

var publicJWTSecrets = map[string]bool{
	"your-secret-key-change-in-production": true,
	"remote-debug-secret-key-2024":         true,
}

// initJWTSecret 没有配置密钥或仍是示例值时，改用数据库里保存的随机密钥
func initJWTSecret(cfg *config.Config) error {
	if cfg.JWT.Secret != "" && !publicJWTSecrets[cfg.JWT.Secret] {
		return nil
	}
	secret, err := models.GetOrCreateSecret("jwt_secret")
	if err != nil {
		return err
	}
	cfg.JWT.Secret = secret
	return nil
}

// initAdmin 初始化管理员账号。没有配置密码或仍是示例值时，生成随机密码并在日志里显示一次
func initAdmin(cfg *config.Config) error {
	exists, err := models.UserExists(cfg.Admin.Username)
	if err != nil {
		return err
	}
	if exists {
		admin, err := models.GetUserByUsername(cfg.Admin.Username)
		if err != nil {
			return err
		}
		if utils.CheckPassword(publicAdminPassword, admin.Password) {
			log.Printf("警告: 管理员 %s 仍在使用公开的默认密码，请立即登录修改", cfg.Admin.Username)
		}
		return nil
	}

	password := cfg.Admin.Password
	generated := password == "" || password == publicAdminPassword
	if generated {
		b := make([]byte, 12)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		password = base64.RawURLEncoding.EncodeToString(b)
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	user, err := models.CreateUser(cfg.Admin.Username, hashedPassword, "admin@localhost")
	if err != nil {
		return err
	}

	// 设置为管理员
	user.Role = "admin"
	user.Balance = 9999
	user.MaxPorts = 100
	user.MaxDevices = 1000
	if err := user.Update(); err != nil {
		return err
	}

	if generated {
		log.Printf("管理员账号已创建: %s，初始密码: %s（只显示这一次，请登录后修改）", cfg.Admin.Username, password)
	} else {
		log.Printf("管理员账号已创建: %s，密码为配置文件中的值", cfg.Admin.Username)
	}
	return nil
}

// serveFrontend 提供前端页面，未匹配到的路径交给前端路由处理
func serveFrontend(r *gin.Engine, dir string) {
	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		log.Printf("未找到 %s，只提供 API", index)
		return
	}
	r.Static("/assets", filepath.Join(dir, "assets"))
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/assets/") {
			utils.NotFound(c, "资源不存在")
			return
		}
		c.File(index)
	})
}
