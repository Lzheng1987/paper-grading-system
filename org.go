package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)
func listSubjectsHandler(c *gin.Context) {
	rows, err := db.Query(`SELECT id,name FROM subjects ORDER BY id`)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id int
		var name string
		rows.Scan(&id, &name)
		out = append(out, gin.H{"id": id, "name": name})
	}
	c.JSON(200, out)
}

func addSubjectHandler(c *gin.Context) {
	var req struct{ Name string `json:"name"` }
	c.ShouldBindJSON(&req)
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(400, gin.H{"error": "科目名称不能为空"})
		return
	}
	r, err := db.Exec(`INSERT INTO subjects(name) VALUES(?)`, req.Name)
	if err != nil {
		c.JSON(500, gin.H{"error": "科目已存在或保存失败"})
		return
	}
	id, _ := r.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id})
}

func delSubjectHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	db.Exec(`DELETE FROM subjects WHERE id=?`, id)
	c.JSON(200, gin.H{"ok": true})
}

func updateSubjectHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct{ Name string }
	c.ShouldBindJSON(&req)
	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(400, gin.H{"error": "科目名称必填"})
		return
	}
	_, err := db.Exec(`UPDATE subjects SET name=? WHERE id=?`, name, id)
	if err != nil {
		c.JSON(500, gin.H{"error": "保存失败"})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func listPapersHandler(c *gin.Context) {
	subID := c.Query("subject_id")
	q := `SELECT p.id,p.title,p.image_path,p.subject_id,s.name FROM papers p LEFT JOIN subjects s ON p.subject_id=s.id`
	args := []interface{}{}
	if subID != "" && subID != "0" {
		q += ` WHERE p.subject_id=?`
		args = append(args, subID)
	}
	q += ` ORDER BY p.id DESC`
	rows, err := db.Query(q, args...)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id int
		var title, image, sname string
		var subID int
		rows.Scan(&id, &title, &image, &subID, &sname)
		imgs := paperImages(id)
		if len(imgs) == 0 {
			imgs = []string{image}
		}
		out = append(out, gin.H{"id": id, "title": title, "image_path": image, "images": imgs, "page_count": len(imgs), "subject_id": subID, "subject": sname})
	}
	c.JSON(200, out)
}

func addPaperHandler(c *gin.Context) {
	title := strings.TrimSpace(c.PostForm("title"))
	subID, _ := strconv.Atoi(c.PostForm("subject_id"))
	if title == "" || subID == 0 {
		c.JSON(400, gin.H{"error": "标题与科目必填"})
		return
	}
	mf, err := c.MultipartForm()
	if err != nil {
		c.JSON(400, gin.H{"error": "请上传试卷图片"})
		return
	}
	files := mf.File["image"]
	if len(files) == 0 {
		c.JSON(400, gin.H{"error": "请上传试卷图片"})
		return
	}
	dir := filepath.Join(dataDir, "uploads", "papers")
	os.MkdirAll(dir, 0o755)
	var rels []string
	for _, fh := range files {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		if ext == "" {
			ext = ".png"
		}
		name := fmt.Sprintf("paper_%d.%s", idSeq(), strings.TrimPrefix(ext, "."))
		dst := filepath.Join(dir, name)
		if err := c.SaveUploadedFile(fh, dst); err != nil {
			continue
		}
		rels = append(rels, "/uploads/papers/"+name)
	}
	if len(rels) == 0 {
		c.JSON(500, gin.H{"error": "保存图片失败"})
		return
	}
	r, err := db.Exec(`INSERT INTO papers(subject_id,title,image_path) VALUES(?,?,?)`, subID, title, rels[0])
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	pid, _ := r.LastInsertId()
	for i, rel := range rels {
		db.Exec(`INSERT INTO paper_images(paper_id,sort,image_path) VALUES(?,?,?)`, pid, i, rel)
	}
	c.JSON(200, gin.H{"ok": true, "id": pid})
}

func delPaperHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	// remove image files
	var single string
	db.QueryRow(`SELECT image_path FROM papers WHERE id=?`, id).Scan(&single)
	for _, img := range paperImages(id) {
		removeUpload(img)
	}
	removeUpload(single)
	db.Exec(`DELETE FROM paper_images WHERE paper_id=?`, id)
	db.Exec(`DELETE FROM papers WHERE id=?`, id)
	c.JSON(200, gin.H{"ok": true})
}

// ---------- 班级管理 ----------

func listClassesHandler(c *gin.Context) {
	rows, err := db.Query(`SELECT id,name FROM classes ORDER BY id`)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id int
		var name string
		rows.Scan(&id, &name)
		var cnt int
		db.QueryRow(`SELECT COUNT(*) FROM class_students WHERE class_id=?`, id).Scan(&cnt)
		out = append(out, gin.H{"id": id, "name": name, "student_count": cnt})
	}
	c.JSON(200, out)
}

func addClassHandler(c *gin.Context) {
	var req struct{ Name string `json:"name"` }
	c.ShouldBindJSON(&req)
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(400, gin.H{"error": "班级名称不能为空"})
		return
	}
	_, err := db.Exec(`INSERT INTO classes(name) VALUES(?)`, req.Name)
	if err != nil {
		c.JSON(500, gin.H{"error": "班级已存在或保存失败"})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func delClassHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	db.Exec(`DELETE FROM classes WHERE id=?`, id)
	db.Exec(`DELETE FROM class_students WHERE class_id=?`, id)
	c.JSON(200, gin.H{"ok": true})
}

// 班级成员
func classStudentsHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	rows, err := db.Query(`SELECT s.id,s.name,s.username FROM class_students cs JOIN students s ON cs.student_id=s.id WHERE cs.class_id=?`, id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, username, name string
		rows.Scan(&id, &name, &username)
		out = append(out, gin.H{"id": id, "name": name, "username": username})
	}
	c.JSON(200, out)
}

func addClassStudentsHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct{ StudentIDs []int `json:"student_ids"` }
	c.ShouldBindJSON(&req)
	for _, sid := range req.StudentIDs {
		db.Exec(`INSERT OR IGNORE INTO class_students(class_id,student_id) VALUES(?,?)`, id, sid)
	}
	c.JSON(200, gin.H{"ok": true})
}

func delClassStudentHandler(c *gin.Context) {
	cid, _ := strconv.Atoi(c.Param("id"))
	sid, _ := strconv.Atoi(c.Param("studentId"))
	db.Exec(`DELETE FROM class_students WHERE class_id=? AND student_id=?`, cid, sid)
	c.JSON(200, gin.H{"ok": true})
}

func listStudentsHandler(c *gin.Context) {
	rows, err := db.Query(`SELECT id,username,name FROM students ORDER BY id`)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	type studentRaw struct {
		id                  int
		username, name      string
	}
	var raws []studentRaw
	for rows.Next() {
		var r studentRaw
		rows.Scan(&r.id, &r.username, &r.name)
		raws = append(raws, r)
	}
	// 每个学生对应的所有班级（按关联表实时查询）
	csRows, err := db.Query(`SELECT cs.class_id,cs.student_id,c.name FROM class_students cs JOIN classes c ON c.id=cs.class_id ORDER BY c.id`)
	if err == nil {
		defer csRows.Close()
		classMap := map[int][]string{}
		for csRows.Next() {
			var cid, sid int
			var cname string
			csRows.Scan(&cid, &sid, &cname)
			classMap[sid] = append(classMap[sid], cname)
		}
		out := make([]gin.H, 0, len(raws))
		for _, r := range raws {
			cls := classMap[r.id]
			if cls == nil {
				cls = []string{}
			}
			out = append(out, gin.H{"id": r.id, "username": r.username, "name": r.name, "classes": cls, "class_names": strings.Join(cls, "、")})
		}
		c.JSON(200, out)
		return
	}
	out := make([]gin.H, 0, len(raws))
	for _, r := range raws {
		out = append(out, gin.H{"id": r.id, "username": r.username, "name": r.name, "classes": []string{}, "class_names": ""})
	}
	c.JSON(200, out)
}

func addStudentHandler(c *gin.Context) {
	var req struct {
		Username string
		Password string
		Name     string
		ClassName string `json:"class_name"`
	}
	c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		c.JSON(400, gin.H{"error": "账号与密码必填"})
		return
	}
	h, _ := hashPass(req.Password)
	r, err := db.Exec(`INSERT INTO students(username,password_hash,name) VALUES(?,?,?)`, strings.TrimSpace(req.Username), string(h), strings.TrimSpace(req.Name))
	if err != nil {
		c.JSON(500, gin.H{"error": "账号已存在或保存失败"})
		return
	}
	studentID, _ := r.LastInsertId()
	// 如果指定了班级，自动查找或创建
	if cn := strings.TrimSpace(req.ClassName); cn != "" {
		var classID int
		err := db.QueryRow(`SELECT id FROM classes WHERE name=?`, cn).Scan(&classID)
		if err != nil {
			cr, _ := db.Exec(`INSERT INTO classes(name) VALUES(?)`, cn)
			cid64, _ := cr.LastInsertId()
			classID = int(cid64)
		}
		db.Exec(`INSERT OR IGNORE INTO class_students(class_id,student_id) VALUES(?,?)`, classID, studentID)
	}
	c.JSON(200, gin.H{"ok": true})
}

func updateStudentHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Username  string
		Password  string
		Name      string
		ClassName string `json:"class_name"`
	}
	c.ShouldBindJSON(&req)
	nh, err := hashPass(req.Password)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	_, e := db.Exec(`UPDATE students SET username=?, name=?, password_hash=? WHERE id=?`, strings.TrimSpace(req.Username), strings.TrimSpace(req.Name), string(nh), id)
	if e != nil {
		c.JSON(500, gin.H{"error": e.Error()})
		return
	}
	// 更新班级关联：清除旧关联，再设置新班级
	cn := strings.TrimSpace(req.ClassName)
	db.Exec(`DELETE FROM class_students WHERE student_id=?`, id)
	if cn != "" {
		var classID int
		err := db.QueryRow(`SELECT id FROM classes WHERE name=?`, cn).Scan(&classID)
		if err != nil {
			cr, _ := db.Exec(`INSERT INTO classes(name) VALUES(?)`, cn)
			cid64, _ := cr.LastInsertId()
			classID = int(cid64)
		}
		db.Exec(`INSERT OR IGNORE INTO class_students(class_id,student_id) VALUES(?,?)`, classID, id)
	}
	c.JSON(200, gin.H{"ok": true})
}

func delStudentHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	db.Exec(`DELETE FROM students WHERE id=?`, id)
	db.Exec(`DELETE FROM class_students WHERE student_id=?`, id)
	c.JSON(200, gin.H{"ok": true})
}

// ---------- 教师管理 ----------

func listTeachersHandler(c *gin.Context) {
	rows, err := db.Query(`SELECT id,username,name FROM teachers ORDER BY id`)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id int
		var username, name string
		rows.Scan(&id, &username, &name)
		out = append(out, gin.H{"id": id, "username": username, "name": name})
	}
	c.JSON(200, out)
}

func addTeacherHandler(c *gin.Context) {
	var req struct {
		Username, Password, Name string
	}
	c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		c.JSON(400, gin.H{"error": "账号与密码必填"})
		return
	}
	h, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	r, err := db.Exec(`INSERT INTO teachers(username,password_hash,name) VALUES(?,?,?)`,
		strings.TrimSpace(req.Username), string(h), strings.TrimSpace(req.Name))
	if err != nil {
		c.JSON(500, gin.H{"error": "账号已存在或保存失败"})
		return
	}
	id, _ := r.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id})
}

func updateTeacherHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Username, Password, Name string
	}
	c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Username) == "" {
		c.JSON(400, gin.H{"error": "账号必填"})
		return
	}
	if req.Password != "" {
		h, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		_, err = db.Exec(`UPDATE teachers SET username=?,password_hash=?,name=? WHERE id=?`,
			strings.TrimSpace(req.Username), string(h), strings.TrimSpace(req.Name), id)
		if err != nil {
			c.JSON(500, gin.H{"error": "账号已存在或保存失败"})
			return
		}
	} else {
		_, err := db.Exec(`UPDATE teachers SET username=?,name=? WHERE id=?`,
			strings.TrimSpace(req.Username), strings.TrimSpace(req.Name), id)
		if err != nil {
			c.JSON(500, gin.H{"error": "账号已存在或保存失败"})
			return
		}
	}
	c.JSON(200, gin.H{"ok": true})
}

func delTeacherHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var cnt int
	db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE teacher_id=?`, id).Scan(&cnt)
	if cnt > 0 {
		c.JSON(400, gin.H{"error": "该教师下还有任务，无法删除"})
		return
	}
	db.Exec(`DELETE FROM teachers WHERE id=?`, id)
	c.JSON(200, gin.H{"ok": true})
}

// ---------- 批量导入 ----------

func importTeachersHandler(c *gin.Context) {
	var req struct {
		Lines []string `json:"lines"`
	}
	c.ShouldBindJSON(&req)
	var results []gin.H
	ok := 0
	for _, line := range req.Lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			results = append(results, gin.H{"line": line, "ok": false, "error": "格式不正确"})
			continue
		}
		username := strings.TrimSpace(parts[0])
		name := strings.TrimSpace(parts[1])
		password := "123456"
		if len(parts) >= 3 && strings.TrimSpace(parts[2]) != "" {
			password = strings.TrimSpace(parts[2])
		}
		h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			results = append(results, gin.H{"line": line, "ok": false, "error": "加密失败"})
			continue
		}
		_, err = db.Exec(`INSERT INTO teachers(username,password_hash,name) VALUES(?,?,?)`, username, string(h), name)
		if err != nil {
			results = append(results, gin.H{"line": line, "ok": false, "error": "账号已存在"})
			continue
		}
		results = append(results, gin.H{"line": line, "ok": true})
		ok++
	}
	c.JSON(200, gin.H{"results": results, "count": ok})
}

func importStudentsHandler(c *gin.Context) {
	var req struct {
		Lines []string `json:"lines"`
	}
	c.ShouldBindJSON(&req)
	var results []gin.H
	ok := 0
	for _, line := range req.Lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			results = append(results, gin.H{"line": line, "ok": false, "error": "格式不正确"})
			continue
		}
		username := strings.TrimSpace(parts[0])
		name := strings.TrimSpace(parts[1])
		password := "123456"
		if len(parts) >= 3 && strings.TrimSpace(parts[2]) != "" {
			password = strings.TrimSpace(parts[2])
		}
		className := ""
		if len(parts) >= 4 {
			className = strings.TrimSpace(parts[3])
		}
		h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			results = append(results, gin.H{"line": line, "ok": false, "error": "加密失败"})
			continue
		}
		r, err := db.Exec(`INSERT INTO students(username,password_hash,name) VALUES(?,?,?)`, username, string(h), name)
		if err != nil {
			results = append(results, gin.H{"line": line, "ok": false, "error": "账号已存在"})
			continue
		}
		studentID, _ := r.LastInsertId()
		// 如果指定了班级，自动查找或创建班级并关联
		if className != "" {
			var classID int
			err := db.QueryRow(`SELECT id FROM classes WHERE name=?`, className).Scan(&classID)
			if err != nil {
				cr, _ := db.Exec(`INSERT INTO classes(name) VALUES(?)`, className)
				cid64, _ := cr.LastInsertId()
				classID = int(cid64)
			}
			db.Exec(`INSERT OR IGNORE INTO class_students(class_id,student_id) VALUES(?,?)`, classID, studentID)
		}
		results = append(results, gin.H{"line": line, "ok": true})
		ok++
	}
	c.JSON(200, gin.H{"results": results, "count": ok})
}