package main

import (
	"encoding/json"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var uniqueID int64

// idSeq returns a time-based unique id for filenames
func idSeq() int64 {
	return time.Now().UnixNano()/1000 + atomic.AddInt64(&uniqueID, 1)
}

func hashPass(p string) ([]byte, error) {
	if p == "" {
		p = "123456"
	}
	return bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
}

// parseJSON is a small helper to decode a string slice
func parseIDs(s string) []int {
	var ids []int
	json.Unmarshal([]byte(s), &ids)
	return ids
}

// imgListJSON encodes a list of image paths to JSON, stored in a TEXT column.
func imgListJSON(paths []string) string {
	if paths == nil {
		paths = []string{}
	}
	b, _ := json.Marshal(paths)
	return string(b)
}

// imgListParse decodes a stored JSON array of paths. Handles legacy single
// value (no brackets) for backward compatibility.
func imgListParse(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return []string{}
	}
	if !strings.HasPrefix(s, "[") {
		return []string{s}
	}
	var out []string
	if json.Unmarshal([]byte(s), &out) != nil {
		return []string{s}
	}
	return out
}

// paperImages returns all page image paths for a paper, in order.
func paperImages(paperID int) []string {
	rows, err := db.Query(`SELECT image_path FROM paper_images WHERE paper_id=? ORDER BY sort`, paperID)
	if err != nil {
		return []string{}
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		rows.Scan(&p)
		out = append(out, p)
	}
	return out
}

func mkAll(path string) {
	os.MkdirAll(path, 0o755)
}

func deleteFile(path string) {
	os.Remove(path)
}