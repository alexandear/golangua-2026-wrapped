package main

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type userData struct {
	ID        int64
	Username  *string
	FirstName *string
	LastName  *string
	IsDeleted bool
}

type chat struct {
	id    int64
	title string
	path  string
}

// readJSONLines calls f for every record of a JSON Lines file.
func readJSONLines[T any](path string, f func(T)) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for dec := json.NewDecoder(file); ; {
		var v T
		if err := dec.Decode(&v); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		f(v)
	}
}

// readUsers returns the latest record of every user.
func readUsers(path string) (map[int64]userData, error) {
	users := make(map[int64]userData)
	err := readJSONLines(path, func(u userData) { users[u.ID] = u })
	if errors.Is(err, fs.ErrNotExist) {
		return users, nil
	}
	return users, err
}

// readChats lists message files, which are named <id>_<title>.
func readChats(dir string) ([]chat, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var chats []chat
	for _, e := range entries {
		prefix, title, ok := strings.Cut(e.Name(), "_")
		id, err := strconv.ParseInt(prefix, 10, 64)
		if ok && err == nil && !e.IsDir() {
			chats = append(chats, chat{id: id, title: title, path: filepath.Join(dir, e.Name())})
		}
	}
	return chats, nil
}

func messagesInYear(path string, year int) ([]map[string]any, error) {
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)

	var keep []map[string]any
	err := readJSONLines(path, func(m map[string]any) {
		date, ok := m["Date"].(float64)
		if ts := time.Unix(int64(date), 0); ok && !ts.Before(start) && ts.Before(end) {
			keep = append(keep, m)
		}
	})
	return keep, err
}

func derefOr[T any](val *T, defaultVal T) T {
	if val == nil {
		return defaultVal
	}
	return *val
}
