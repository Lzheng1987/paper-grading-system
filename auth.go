package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Session struct {
	Token  string `json:"token"`
	Role   string `json:"role"`
	UserID int    `json:"user_id"`
	Name   string `json:"name"`
	User   gin.H  `json:"user"`
}

func randToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func loginHandler(c *gin.Context) {
	var req struct {
		Role     string `json:"role"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "参数错误"})
		return
	}
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))
	var table, idCol string
	var id int
	var hash, name string
	if req.Role == "teacher" {
		table, idCol = "teachers", "id"
		err := db.QueryRow(`SELECT id,password_hash,name FROM teachers WHERE username=?`, req.Username).Scan(&id, &hash, &name)
		if err != nil {
			c.JSON(401, gin.H{"error": "用户名或密码错误"})
			return
		}
	} else if req.Role == "student" {
		table, idCol = "students", "id"
		err := db.QueryRow(`SELECT id,password_hash,name FROM students WHERE username=?`, req.Username).Scan(&id, &hash, &name)
		if err != nil {
			c.JSON(401, gin.H{"error": "用户名或密码错误"})
			return
		}
	} else {
		c.JSON(400, gin.H{"error": "角色不正确"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		c.JSON(401, gin.H{"error": "用户名或密码错误"})
		return
	}
	token := randToken()
	db.Exec(`INSERT INTO sessions(token,role,user_id) VALUES(?,?,?)`, token, req.Role, id)
	_ = table
	_ = idCol
	c.JSON(200, Session{Token: token, Role: req.Role, UserID: id, Name: name, User: gin.H{"id": id, "name": name, "username": req.Username}})
}

func logoutHandler(c *gin.Context) {
	t := bearer(c)
	if t != "" {
		db.Exec(`DELETE FROM sessions WHERE token=?`, t)
	}
	c.JSON(200, gin.H{"ok": true})
}

func bearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// current returns session user or nil
func current(c *gin.Context) (*Session, bool) {
	t := bearer(c)
	if t == "" {
		return nil, false
	}
	var role string
	var userID int
	err := db.QueryRow(`SELECT role,user_id FROM sessions WHERE token=?`, t).Scan(&role, &userID)
	if err != nil {
		return nil, false
	}
	var name string
	if role == "teacher" {
		db.QueryRow(`SELECT name FROM teachers WHERE id=?`, userID).Scan(&name)
	} else {
		db.QueryRow(`SELECT name FROM students WHERE id=?`, userID).Scan(&name)
	}
	return &Session{Role: role, UserID: userID, Name: name}, true
}

func meHandler(c *gin.Context) {
	s, ok := current(c)
	if !ok {
		c.JSON(401, gin.H{"error": "未登录"})
		return
	}
	var user gin.H
	if s.Role == "teacher" {
		var n string
		db.QueryRow(`SELECT name FROM teachers WHERE id=?`, s.UserID).Scan(&n)
		user = gin.H{"id": s.UserID, "name": n}
	} else {
		var n string
		db.QueryRow(`SELECT name FROM students WHERE id=?`, s.UserID).Scan(&n)
		user = gin.H{"id": s.UserID, "name": n}
	}
	c.JSON(200, gin.H{"role": s.Role, "user": user})
}

// requireRole builds middleware requiring role
func requireRole(roles ...string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		s, ok := current(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			return
		}
		if !allowed[s.Role] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "无权访问"})
			return
		}
		c.Set("session", s)
		c.Set("uid", strconv.Itoa(s.UserID))
		c.Next()
	}
}

func sid(c *gin.Context) int {
	v, _ := c.Get("session")
	s := v.(*Session)
	return s.UserID
}

func changePasswordHandler(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "参数错误"})
		return
	}
	s, ok := current(c)
	if !ok {
		c.JSON(401, gin.H{"error": "未登录"})
		return
	}
	var table string
	switch s.Role {
	case "teacher":
		table = "teachers"
	case "student":
		table = "students"
	default:
		c.JSON(400, gin.H{"error": "不支持的角色"})
		return
	}
	var hash string
	err := db.QueryRow(`SELECT password_hash FROM `+table+` WHERE id=?`, s.UserID).Scan(&hash)
	if err != nil {
		c.JSON(500, gin.H{"error": "用户不存在"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.OldPassword)) != nil {
		c.JSON(401, gin.H{"error": "原密码错误"})
		return
	}
	if len(req.NewPassword) < 6 {
		c.JSON(400, gin.H{"error": "新密码至少6位"})
		return
	}
	nh, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	db.Exec(`UPDATE `+table+` SET password_hash=? WHERE id=?`, string(nh), s.UserID)
	c.JSON(200, gin.H{"ok": true})
}
