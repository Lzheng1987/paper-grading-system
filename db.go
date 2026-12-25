package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

// DB is sqlite base directory
var dataDir string

func initDB() {
	var err error
	db, err = sql.Open("sqlite", dataDir+"/exam.db")
	if err != nil {
		log.Fatal("打开数据库失败:", err)
	}
	db.SetMaxOpenConns(8)
	db.Ping()
	// 开启 WAL 与忙等待，避免读写/嵌套查询时的锁冲突
	db.Exec(`PRAGMA journal_mode=WAL;`)
	db.Exec(`PRAGMA busy_timeout=10000;`)
	db.Exec(`PRAGMA synchronous=NORMAL;`)
	schema()
	seed()
}

func schema() {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS teachers(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			name TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS students(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			name TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS classes(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS class_students(
			class_id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			PRIMARY KEY(class_id, student_id)
		)`,
		`CREATE TABLE IF NOT EXISTS subjects(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS papers(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subject_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			image_path TEXT NOT NULL,
			created_at TEXT DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE TABLE IF NOT EXISTS paper_images(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			paper_id INTEGER NOT NULL,
			sort INTEGER NOT NULL DEFAULT 0,
			image_path TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS tasks(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			kind TEXT NOT NULL DEFAULT '考试',
			paper_id INTEGER NOT NULL,
			teacher_id INTEGER NOT NULL,
			scope_type TEXT NOT NULL DEFAULT 'all',
			scope_ids TEXT NOT NULL DEFAULT '[]',
			deadline TEXT,
			created_at TEXT DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE TABLE IF NOT EXISTS submissions(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT '待作',
			answer_image TEXT,
			grade_image TEXT,
			score TEXT,
			note TEXT,
			created_at TEXT DEFAULT (datetime('now','localtime')),
			submitted_at TEXT,
			UNIQUE(task_id, student_id)
		)`,
		`CREATE TABLE IF NOT EXISTS sessions(
			token TEXT PRIMARY KEY,
			role TEXT NOT NULL,
			user_id INTEGER NOT NULL,
			created_at TEXT DEFAULT (datetime('now','localtime'))
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			log.Fatal("建表失败:", err)
		}
	}
}

func seed() {
	// 默认账号
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM teachers`).Scan(&n)
	if n == 0 {
		h, _ := bcrypt.GenerateFromPassword([]byte("teacher123"), bcrypt.DefaultCost)
		ih, _ := bcrypt.GenerateFromPassword([]byte("teacher123"), bcrypt.DefaultCost)
		db.Exec(`INSERT INTO teachers(username,password_hash,name) VALUES(?,?,?)`, "teacher", string(h), "张老师")
		db.Exec(`INSERT INTO teachers(username,password_hash,name) VALUES(?,?,?)`, "teacher2", string(ih), "李老师")
	}
	db.QueryRow(`SELECT COUNT(*) FROM students`).Scan(&n)
	if n == 0 {
		h, _ := bcrypt.GenerateFromPassword([]byte("student123"), bcrypt.DefaultCost)
		ih, _ := bcrypt.GenerateFromPassword([]byte("student123"), bcrypt.DefaultCost)
		for _, s := range []struct{ u, n string }{
			{"student1", "王小明"}, {"student2", "李小红"}, {"student3", "赵小刚"},
			{"student4", "陈小丽"}, {"student5", "刘小军"},
		} {
			hh := h
			if s.u == "student2" {
				hh = ih
			}
			db.Exec(`INSERT INTO students(username,password_hash,name) VALUES(?,?,?)`, s.u, string(hh), s.n)
		}
	}

	ensureSubject := func(name string) int {
		var id int64
		db.QueryRow(`SELECT id FROM subjects WHERE name=?`, name).Scan(&id)
		if id == 0 {
			r, _ := db.Exec(`INSERT INTO subjects(name) VALUES(?)`, name)
			id, _ = r.LastInsertId()
		}
		return int(id)
	}
	// 默认班级并关联学生
	ensureClass := func(name string, studentNames []string) {
		var cid int64
		db.QueryRow(`SELECT id FROM classes WHERE name=?`, name).Scan(&cid)
		if cid == 0 {
			r, _ := db.Exec(`INSERT INTO classes(name) VALUES(?)`, name)
			cid, _ = r.LastInsertId()
		}
		for _, sn := range studentNames {
			var sid int
			db.QueryRow(`SELECT id FROM students WHERE name=?`, sn).Scan(&sid)
			if sid != 0 {
				db.Exec(`INSERT OR IGNORE INTO class_students(class_id,student_id) VALUES(?,?)`, cid, sid)
			}
		}
	}
	c1 := ensureSubject("语文")
	c2 := ensureSubject("数学")
	c3 := ensureSubject("英语")
	_ = c1
	_ = c2
	_ = c3
	ensureClass("七年级一班", []string{"王小明", "李小红", "赵小刚"})
	ensureClass("七年级二班", []string{"陈小丽", "刘小军"})
}