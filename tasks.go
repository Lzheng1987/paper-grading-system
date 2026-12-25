package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func listTasksHandler(c *gin.Context) {
	rows, err := db.Query(`SELECT id,title,kind,paper_id,teacher_id,scope_type,scope_ids,deadline,created_at FROM tasks ORDER BY id DESC`)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, paperID, teacherID int
		var title, kind, scopeType, scopeIDs, deadline, created string
		rows.Scan(&id, &title, &kind, &paperID, &teacherID, &scopeType, &scopeIDs, &deadline, &created)
		var paperTitle string
		db.QueryRow(`SELECT title FROM papers WHERE id=?`, paperID).Scan(&paperTitle)
		var cnt, submittedCnt, gradedCnt int
		db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE task_id=?`, id).Scan(&cnt)
		db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE task_id=? AND status IN ('已提交','批阅中','已批阅')`, id).Scan(&submittedCnt)
		db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE task_id=? AND status='已批阅'`, id).Scan(&gradedCnt)
		out = append(out, gin.H{
			"id": id, "title": title, "kind": kind, "paper_id": paperID, "paper_title": paperTitle,
			"scope_type": scopeType, "scope_ids": parseIDs(scopeIDs), "deadline": deadline, "created_at": created,
			"submission_count": cnt, "submitted_count": submittedCnt, "graded_count": gradedCnt,
		})
	}
	c.JSON(200, out)
}

func createTaskHandler(c *gin.Context) {
	var req struct {
		Title     string   `json:"title"`
		Kind      string   `json:"kind"`
		PaperID   int      `json:"paper_id"`
		ScopeType string   `json:"scope_type"`
		ScopeIDs  []int    `json:"scope_ids"`
		Deadline  string   `json:"deadline"`
	}
	c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Title) == "" || req.PaperID == 0 {
		c.JSON(400, gin.H{"error": "标题与试卷必填"})
		return
	}
	if req.ScopeType == "" {
		req.ScopeType = "all"
	}
	if req.Kind == "" {
		req.Kind = "考试"
	}
	sids, _ := json.Marshal(req.ScopeIDs)
	r, err := db.Exec(`INSERT INTO tasks(title,kind,paper_id,teacher_id,scope_type,scope_ids,deadline) VALUES(?,?,?,?,?,?,?)`,
		req.Title, req.Kind, req.PaperID, sid(c), req.ScopeType, string(sids), req.Deadline)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := r.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id})
}

func deleteTaskHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	// resolve answer/grade files to delete
	rows, err := db.Query(`SELECT answer_image,grade_image FROM submissions WHERE task_id=?`, id)
	if err == nil {
		for rows.Next() {
			var a, g string
			rows.Scan(&a, &g)
			for _, p := range imgListParse(a) {
				removeUpload(p)
			}
			for _, p := range imgListParse(g) {
				removeUpload(p)
			}
		}
		rows.Close()
	}
	db.Exec(`DELETE FROM submissions WHERE task_id=?`, id)
	db.Exec(`DELETE FROM tasks WHERE id=?`, id)
	c.JSON(200, gin.H{"ok": true})
}

// submissions for a task (teacher grading list)
func taskSubmissionsHandler(c *gin.Context) {
	tid, _ := strconv.Atoi(c.Param("id"))
	rows, err := db.Query(`SELECT sub.id,sub.student_id,s.name,sub.status,sub.answer_image,sub.grade_image,sub.score,sub.note,sub.submitted_at,sub.created_at
		FROM submissions sub JOIN students s ON sub.student_id=s.id WHERE sub.task_id=? ORDER BY sub.id`, tid)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var subID, studentID int
		var studentName, status, answer, grade, score, note, submitted, created string
		rows.Scan(&subID, &studentID, &studentName, &status, &answer, &grade, &score, &note, &submitted, &created)
		out = append(out, gin.H{
			"id": subID, "student_id": studentID, "student_name": studentName, "status": status,
			"answer_image": answer, "answer_images": imgListParse(answer), "grade_image": grade, "grade_images": imgListParse(grade), "score": score, "note": note, "submitted_at": submitted, "created_at": created,
		})
	}
	c.JSON(200, out)
}

// teacher submits grading (multipart: score, note + grade_image files)
func saveGradeHandler(c *gin.Context) {
	subID, _ := strconv.Atoi(c.Param("id"))
	score := c.PostForm("score")
	note := c.PostForm("note")
	draft := c.PostForm("draft")
	mkdirs("uploads/grades")
	var gradePaths []string
	if mf, err := c.MultipartForm(); err == nil {
		for _, fh := range mf.File["image"] {
			name := "grade_" + strconv.FormatInt(idSeq(), 10) + ".png"
			dst := dataDir + "/uploads/grades/" + name
			if err := c.SaveUploadedFile(fh, dst); err == nil {
				gradePaths = append(gradePaths, "/uploads/grades/"+name)
			}
		}
	}
	gradeJSON := imgListJSON(gradePaths)
	var old string
	db.QueryRow(`SELECT grade_image FROM submissions WHERE id=?`, subID).Scan(&old)
	status := "已批阅"
	if draft == "1" {
		status = "批阅中"
	}
	db.Exec(`UPDATE submissions SET score=?,note=?,grade_image=?,status=? WHERE id=?`, score, note, gradeJSON, status, subID)
	for _, o := range imgListParse(old) {
		removeUpload(o)
	}
	c.JSON(200, gin.H{"ok": true, "grade_image": gradeJSON, "status": status})
}

func removeUpload(path string) {
	if strings.HasPrefix(path, "/uploads/") {
		deleteFile(dataDir + strings.TrimPrefix(path, "/uploads"))
	}
}

func mkdirs(rel string) {
	mkAll(dataDir + "/" + rel)
}

var _ = http.StatusOK