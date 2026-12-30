package httpx

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	UserKey   = "log.user"
	reasonKey = "log.reason"
	bodyKey   = "log.body"
)

func requestLog(c *gin.Context) {
	start := time.Now()

	c.Next()

	line := fmt.Sprintf("%s | %d | %s %s | %s",
		start.Format("2006/01/02 15:04:05"),
		c.Writer.Status(),
		c.Request.Method,
		c.Request.URL.RequestURI(),
		time.Since(start))

	if user := c.GetString(UserKey); user != "" {
		line += " | " + user
	}

	if body := c.GetString(bodyKey); body != "" {
		line += " | corp: " + body
	}

	if location := c.Writer.Header().Get("Location"); location != "" {
		line += " | creat: " + location
	}

	if reason := c.GetString(reasonKey); reason != "" {
		line += fmt.Sprintf(" | motiv: %q", reason)
	}
	fmt.Fprintln(gin.DefaultWriter, line)
}

func LogToFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	out := io.MultiWriter(os.Stdout, file)
	log.SetOutput(out)
	gin.DefaultWriter = out
	gin.DefaultErrorWriter = out
	return nil
}
