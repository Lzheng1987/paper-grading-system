package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webFS embed.FS

const port = ":10016"

func main() {
	dataDir = dataRoot()
	os.MkdirAll(filepath.Join(dataDir, "uploads", "papers"), 0o755)
	os.MkdirAll(filepath.Join(dataDir, "uploads", "answers"), 0o755)
	os.MkdirAll(filepath.Join(dataDir, "uploads", "grades"), 0o755)
	initDB()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// uploads static (filesystem, not embedded)
	r.StaticFS("/uploads", http.Dir(filepath.Join(dataDir, "uploads")))

	api := r.Group("/api")
	{
		api.POST("/login", loginHandler)
		api.POST("/logout", logoutHandler)
		api.GET("/me", meHandler)
		api.POST("/change-password", changePasswordHandler)

		teacher := api.Group("")
		teacher.Use(requireRole("teacher"))
		{
			// 科目/试卷
			teacher.GET("/subjects", listSubjectsHandler)
			teacher.POST("/subjects", addSubjectHandler)
			teacher.PUT("/subjects/:id", updateSubjectHandler)
			teacher.DELETE("/subjects/:id", delSubjectHandler)
			teacher.GET("/papers", listPapersHandler)
			teacher.POST("/papers", addPaperHandler)
			teacher.DELETE("/papers/:id", delPaperHandler)
			// 班级
			teacher.GET("/classes", listClassesHandler)
			teacher.POST("/classes", addClassHandler)
			teacher.DELETE("/classes/:id", delClassHandler)
			teacher.GET("/classes/:id/students", classStudentsHandler)
			teacher.POST("/classes/:id/students", addClassStudentsHandler)
			teacher.DELETE("/classes/:id/students/:studentId", delClassStudentHandler)
			// 学生
			teacher.GET("/students", listStudentsHandler)
			teacher.POST("/students", addStudentHandler)
			teacher.PUT("/students/:id", updateStudentHandler)
			teacher.DELETE("/students/:id", delStudentHandler)
			// 任务
			teacher.GET("/tasks", listTasksHandler)
			teacher.POST("/tasks", createTaskHandler)
			teacher.DELETE("/tasks/:id", deleteTaskHandler)
			teacher.GET("/tasks/:id/submissions", taskSubmissionsHandler)
			// 批阅
			teacher.POST("/submissions/:id/grade", saveGradeHandler)
			// 教师管理
			teacher.GET("/teachers", listTeachersHandler)
			teacher.POST("/teachers", addTeacherHandler)
			teacher.PUT("/teachers/:id", updateTeacherHandler)
			teacher.DELETE("/teachers/:id", delTeacherHandler)
			teacher.POST("/teachers/import", importTeachersHandler)
			// 导入学生
			teacher.POST("/students/import", importStudentsHandler)
		}

		student := api.Group("")
		student.Use(requireRole("student"))
		{
			student.GET("/student/tasks", studentTasksHandler)
			student.GET("/student/tasks/:id", openTaskHandler)
			student.POST("/student/submissions/:id/save", saveAnswerHandler)
			student.POST("/student/submissions/:id/submit", submitAnswerHandler)
			student.GET("/student/submissions", studentSubmissionsHandler)
		}
	}

	// frontend static from embedded
	sub, _ := fs.Sub(webFS, "web")
	r.NoRoute(func(c *gin.Context) {
		http.FileServer(http.FS(sub)).ServeHTTP(c.Writer, c.Request)
	})

	log.Println("试卷手写批阅系统已启动: http://localhost" + port)
	r.Run(port)
}

func dataRoot() string {
	wd, _ := os.Getwd()
	dir := filepath.Join(wd, "data")
	os.MkdirAll(dir, 0o755)
	return dir
}