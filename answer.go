package main

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// studentTaskIDs returns tasks assigned to a student
func studentTaskIDs(studentID int) ([]int, error) {
	rows, err := db.Query(`SELECT id,scope_type,scope_ids FROM tasks ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		var scopeType, scopeIDs string
		rows.Scan(&id, &scopeType, &scopeIDs)
		if scopeCovers(scopeType, parseIDs(scopeIDs), studentID) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func scopeCovers(t string, ids []int, studentID int) bool {
	switch t {
	case "all":
		return true
	case "class":
		var c int
		db.QueryRow(`SELECT COUNT(*) FROM class_students WHERE student_id=? AND class_id IN (SELECT class_id FROM class_students WHERE student_id=?)`, studentID, studentID).Scan(&c)
		return c > 0
	case "student":
		for _, i := range ids {
			if i == studentID {
				return true
			}
		}
	}
	return false
}

func studentTasksHandler(c *gin.Context) {
	uid := sid(c)
	ids, err := studentTaskIDs(uid)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	out := []gin.H{}
	for _, id := range ids {
		row, ok := taskCard(id, uid)
		if ok {
			out = append(out, row)
		}
	}
	c.JSON(200, out)
}

func taskCard(taskID, studentID int) (gin.H, bool) {
	var id, paperID int
	var title, kind, scopeType, scopeIDs, deadline, created string
	err := db.QueryRow(`SELECT id,title,kind,paper_id,scope_type,scope_ids,deadline,created_at FROM tasks WHERE id=?`, taskID).Scan(&id, &title, &kind, &paperID, &scopeType, &scopeIDs, &deadline, &created)
	if err != nil {
		return nil, false
	}
	var paperTitle, paperImage string
	db.QueryRow(`SELECT title,image_path FROM papers WHERE id=?`, paperID).Scan(&paperTitle, &paperImage)
	// student's submission
	status := "待作"
	var subID int
	var answer, submitted string
	db.QueryRow(`SELECT id,status,answer_image,submitted_at FROM submissions WHERE task_id=? AND student_id=?`, taskID, studentID).Scan(&subID, &status, &answer, &submitted)
	return gin.H{
		"id": id, "title": title, "kind": kind, "paper_id": paperID, "paper_title": paperTitle, "paper_image": paperImage,
		"paper_images": paperImages(paperID),
		"deadline": deadline, "created_at": created, "status": status, "submission_id": subID, "answer_image": answer, "answer_images": imgListParse(answer), "submitted_at": submitted,
	}, true
}

// open task → get/create submission
func openTaskHandler(c *gin.Context) {
	tid, _ := strconv.Atoi(c.Param("id"))
	uid := sid(c)
	covered := false
	ids, _ := studentTaskIDs(uid)
	for _, i := range ids {
		if i == tid {
			covered = true
		}
	}
	if !covered {
		c.JSON(403, gin.H{"error": "该任务未分配给你"})
		return
	}
	// get or create submission
	var subID int
	err := db.QueryRow(`SELECT id FROM submissions WHERE task_id=? AND student_id=?`, tid, uid).Scan(&subID)
	if err != nil {
		r, _ := db.Exec(`INSERT INTO submissions(task_id,student_id,status) VALUES(?,?,?)`, tid, uid, "待作")
		subID64, _ := r.LastInsertId()
		subID = int(subID64)
	}
	card, _ := taskCard(tid, uid)
	card["submission_id"] = subID
	c.JSON(200, card)
}

// save student answer (multipart answer_image file)
func saveAnswerHandler(c *gin.Context) {
	subID, _ := strconv.Atoi(c.Param("id"))
	uid := sid(c)
	// ownership check
	var taskID, owner int
	db.QueryRow(`SELECT task_id,student_id FROM submissions WHERE id=?`, subID).Scan(&taskID, &owner)
	if owner != uid {
		c.JSON(403, gin.H{"error": "无权操作"})
		return
	}
	var status string
	db.QueryRow(`SELECT status FROM submissions WHERE id=?`, subID).Scan(&status)
	if status != "待作" {
		c.JSON(400, gin.H{"error": "已提交，不能修改"})
		return
	}
	mkAll("uploads/answers")
	mf, e := c.MultipartForm()
	if e != nil {
		c.JSON(400, gin.H{"error": "缺少图片"})
		return
	}
	files := mf.File["image"]
	if len(files) == 0 {
		c.JSON(400, gin.H{"error": "缺少图片"})
		return
	}
	var rels []string
	for _, fh := range files {
		n := "answer_" + strconv.FormatInt(idSeq(), 10) + ".png"
		if err := c.SaveUploadedFile(fh, dataDir+"/uploads/answers/"+n); err == nil {
			rels = append(rels, "/uploads/answers/"+n)
		}
	}
	if len(rels) == 0 {
		c.JSON(500, gin.H{"error": "保存失败"})
		return
	}
	var old string
	db.QueryRow(`SELECT answer_image FROM submissions WHERE id=?`, subID).Scan(&old)
	rel := imgListJSON(rels)
	db.Exec(`UPDATE submissions SET answer_image=? WHERE id=?`, rel, subID)
	for _, o := range imgListParse(old) {
		removeUpload(o)
	}
	c.JSON(200, gin.H{"ok": true, "answer_image": rel})
}

// student submits (mark status as submitted)
func submitAnswerHandler(c *gin.Context) {
	subID, _ := strconv.Atoi(c.Param("id"))
	uid := sid(c)
	var owner int
	db.QueryRow(`SELECT student_id FROM submissions WHERE id=?`, subID).Scan(&owner)
	if owner != uid {
		c.JSON(403, gin.H{"error": "无权操作"})
		return
	}
	db.Exec(`UPDATE submissions SET status='已提交', submitted_at=datetime('now','localtime') WHERE id=?`, subID)
	c.JSON(200, gin.H{"ok": true})
}

func studentSubmissionsHandler(c *gin.Context) {
	uid := sid(c)
	rows, err := db.Query(`SELECT sub.id,sub.task_id,t.title,t.kind,p.image_path,p.id,sub.answer_image,sub.status,sub.score,sub.grade_image,sub.note
		FROM submissions sub
		JOIN tasks t ON sub.task_id=t.id
		JOIN papers p ON t.paper_id=p.id
		WHERE sub.student_id=? ORDER BY sub.id DESC`, uid)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var subID, taskID, paperID int
		var title, kind, image, answer, status, score, grade, note string
		rows.Scan(&subID, &taskID, &title, &kind, &image, &paperID, &answer, &status, &score, &grade, &note)
		paperImgs := paperImages(paperID)
		if len(paperImgs) == 0 {
			paperImgs = []string{image}
		}
		out = append(out, gin.H{"submission_id": subID, "task_id": taskID, "title": title, "kind": kind, "paper_image": image, "paper_images": paperImgs, "status": status, "score": score, "grade_image": grade, "grade_images": imgListParse(grade), "answer_image": answer, "answer_images": imgListParse(answer), "note": note})
	}
	c.JSON(200, out)
}