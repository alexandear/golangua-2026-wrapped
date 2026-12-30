// Command build regenerates index.html from a chat history dump.
package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	year         = 2026
	historyFile  = "1204859208_GolangUA"
	statsFile    = "year_in_review_2026.json"
	messageURL   = "https://t.me/golang_ua_official/"
	maxSpikes    = 6
	maxTalks     = 8
	maxTopics    = 8
	placeholder  = "__DATA__"
	dateLayout   = time.DateOnly
	timeZoneName = "Europe/Kyiv"
)

//go:embed page.tmpl
var page string

// manual holds hand-written titles for days that the conversation list does not describe.
var manual = map[string]spike{
	"2026-02-17": {Title: "«Віктор» із фейковою вакансією і перевірка, хто тут справжній", ID: 103665},
	"2026-02-19": {Title: "Тестові від AI, суперечки про соціалізм і чи потрібна Cobra", ID: 104663},
	"2026-03-13": {Title: "Після марафону: мова, найм і архітектура", ID: 109215},
}

type conversation struct {
	Title        string `json:"title"`
	Channel      string `json:"channel"`
	Messages     int    `json:"messages"`
	Participants int    `json:"participants"`
	Start        string `json:"start"`
	Link         string `json:"link"`
}

type stats struct {
	Meta struct {
		TotalMessages int `json:"total_messages"`
	} `json:"meta"`
	LongConversations struct {
		Top             []conversation `json:"top"`
		TopOutsideFlood []conversation `json:"top_outside_flood"`
	} `json:"long_conversations"`
	MainTopics struct {
		Topics []struct {
			Title       string  `json:"title"`
			Percent     float64 `json:"percent"`
			Percent2025 float64 `json:"percent_2025"`
		} `json:"topics"`
	} `json:"main_topics"`
	Extras struct {
		AITools   map[string]int `json:"ai_tools_mentions"`
		Languages map[string]int `json:"programming_languages_mentions"`
	} `json:"extras"`
}

type spike struct {
	Date  string `json:"date"`
	N     int    `json:"n"`
	Title string `json:"title"`
	ID    int    `json:"id"`
}

type talk struct {
	Date    string `json:"date"`
	N       int    `json:"n"`
	People  int    `json:"people"`
	Channel string `json:"channel"`
	Title   string `json:"title"`
	Link    string `json:"link"`
}

type pageData struct {
	Days   [][2]int `json:"days"` // message count and ID of the message to open
	Spikes []spike  `json:"spikes"`
	Talks  []talk   `json:"talks"`
	Topics [][3]any `json:"topics"`
	AI     [][2]any `json:"ai"`
	Langs  [][2]any `json:"langs"`
}

type day struct {
	count, firstID int
}

func main() {
	history := flag.String("history", "history_2026", "directory with the chat dump and "+statsFile)
	out := flag.String("out", "index.html", "output file")
	flag.Parse()

	if err := run(*history, *out); err != nil {
		log.Fatal(err)
	}
}

func run(history, out string) error {
	raw, err := os.ReadFile(filepath.Join(history, statsFile))
	if err != nil {
		return err
	}
	var st stats
	if err := json.Unmarshal(raw, &st); err != nil {
		return err
	}

	days, total, err := readDays(filepath.Join(history, historyFile))
	if err != nil {
		return err
	}
	if total != st.Meta.TotalMessages {
		return fmt.Errorf("dump has %d messages, %s has %d", total, statsFile, st.Meta.TotalMessages)
	}

	data, err := newPageData(st, days)
	if err != nil {
		return err
	}
	// json.Marshal escapes "<", so the result is safe inside a script element.
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(out, []byte(strings.Replace(page, placeholder, string(encoded), 1)), 0o644)
}

// readDays counts user messages per Kyiv calendar day.
func readDays(path string) (map[string]day, int, error) {
	loc, err := time.LoadLocation(timeZoneName)
	if err != nil {
		return nil, 0, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}

	type message struct {
		Type string `json:"_"`
		ID   int
		Date int64
	}
	var messages []message
	for dec := json.NewDecoder(bytes.NewReader(raw)); ; {
		var m message
		if err := dec.Decode(&m); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, 0, err
		}
		if m.Type == "TL_message" && time.Unix(m.Date, 0).In(loc).Year() == year {
			messages = append(messages, m)
		}
	}
	slices.SortFunc(messages, func(a, b message) int {
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(a.ID, b.ID))
	})

	days := make(map[string]day)
	for _, m := range messages {
		key := time.Unix(m.Date, 0).In(loc).Format(dateLayout)
		d := days[key]
		if d.count == 0 {
			d.firstID = m.ID
		}
		d.count++
		days[key] = d
	}
	return days, len(messages), nil
}

func newPageData(st stats, days map[string]day) (pageData, error) {
	var data pageData

	// the longest conversation that started on each day
	best := make(map[string]conversation)
	for _, c := range slices.Concat(st.LongConversations.Top, st.LongConversations.TopOutsideFlood) {
		date := c.Start[:len(dateLayout)]
		if c.Messages > best[date].Messages {
			best[date] = c
		}
	}

	dates := slices.Sorted(maps.Keys(days))
	if len(dates) == 0 {
		return data, errors.New("no messages")
	}
	last := dates[len(dates)-1]
	for t := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC); t.Format(dateLayout) <= last; t = t.AddDate(0, 0, 1) {
		date := t.Format(dateLayout)
		d, id := days[date], 0
		if d.count > 0 {
			id = d.firstID
			if c, ok := best[date]; ok {
				var err error
				if id, err = messageID(c.Link); err != nil {
					return data, err
				}
			}
		}
		data.Days = append(data.Days, [2]int{d.count, id})
	}

	slices.SortStableFunc(dates, func(a, b string) int { return cmp.Compare(days[b].count, days[a].count) })
	for _, date := range dates[:min(maxSpikes, len(dates))] {
		s, ok := manual[date]
		if !ok {
			c, found := best[date]
			if !found {
				return data, fmt.Errorf("no title for %s: add it to the manual map", date)
			}
			id, err := messageID(c.Link)
			if err != nil {
				return data, err
			}
			s = spike{Title: c.Title, ID: id}
		}
		s.Date, s.N = date, days[date].count
		data.Spikes = append(data.Spikes, s)
	}

	for _, c := range st.LongConversations.Top[:min(maxTalks, len(st.LongConversations.Top))] {
		data.Talks = append(data.Talks, talk{c.Start[:len(dateLayout)], c.Messages, c.Participants, c.Channel, c.Title, c.Link})
	}
	for _, t := range st.MainTopics.Topics[:min(maxTopics, len(st.MainTopics.Topics))] {
		data.Topics = append(data.Topics, [3]any{t.Title, t.Percent, t.Percent2025})
	}
	data.AI = ranked(st.Extras.AITools)
	data.Langs = ranked(st.Extras.Languages)
	return data, nil
}

func messageID(link string) (int, error) {
	return strconv.Atoi(strings.TrimPrefix(link, messageURL))
}

// ranked orders names by descending count.
func ranked(counts map[string]int) [][2]any {
	names := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	res := make([][2]any, len(names))
	for i, name := range names {
		res[i] = [2]any{name, counts[name]}
	}
	return res
}
