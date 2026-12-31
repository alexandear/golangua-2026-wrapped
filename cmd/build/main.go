// Command build regenerates web/index.html from a chat history dump.
package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/csv"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"

	"github.com/alexandear/golangua-2026-wrapped/internal/markdown"
)

const (
	year        = 2026
	historyFile = "1204859208_GolangUA"
	statsFile   = "year_in_review_2026.json"
	sendersFile = "golangua_senders.csv"
	// everyone who reacted to each message: the dump lists only the latest few
	reactionsFile = "golangua_reactions.jsonl"
	// only the full history keeps user records, it lies next to the year's slice
	usersFile   = "../history/users"
	messageURL  = "https://t.me/golang_ua_official/"
	maxSpikes   = 6
	maxTalks    = 10
	maxAuthors  = 10
	maxReacted  = 4
	maxReactors = 4
	deletedName = "видалений акаунт"
	unknownName = "невідомий учасник"
	maxTopics   = 8
	maxChannels = 4
	maxEmoji    = 5
	maxFavorite = 2
	// those who never wrote get their own numbers from this many reactions
	minReactions = 10
	placeholder  = "__DATA__"
	reviewFile   = "docs/2025_yearinreview_GolangUA.md"

	gopherPlaceholder = "__GOPHER__"
	dateLayout        = time.DateOnly
	timeZoneName      = "Europe/Kyiv"
)

//go:embed page.tmpl
var page string

// manual holds hand-written day titles that take precedence over the conversation list.
var manual = map[string]spike{
	"2026-02-13": {Title: "Пастка context.Canceled, Docker-образ на 10 ГБ і чи етично працювати на казино", ID: 102239},
	"2026-02-17": {Title: "Вакансія від «Віктора», новенька в чаті й полювання на ботів", ID: 103531},
	"2026-02-19": {Title: "Тестове на 12 годин, соціалізм проти приватної власності й претензії до Cobra", ID: 104657},
	"2026-03-13": {Title: "Кого наймають у Genesis і SKELAR, DDD без ООП та SQLite на 5 тисяч RPS", ID: 109533},
	"2026-05-21": {Title: "«Are you eligible for mobilization?» на співбесіді та план перейти в embedded", ID: 119473},
}

// ukrainian holds first and last names that the profiles spell in Latin letters.
var ukrainian = map[string][2]string{
	"Ox101010":      {"Микола", "С"},
	"alexandear":    {"Олександр", "Р."},
	"andrsj":        {"Андрій", "Д."},
	"arbrix":        {"Іван", "К."},
	"maxisgrom":     {"Макс", "Г."},
	"we_are_boo":    {"Артем", "З."},
	"yura_korovkin": {"Юрій", "К."},
}

// restored names people whose accounts are deleted, by sender ID.
var restored = map[string]string{
	"406830545": "Олег Б. @baibula",
}

// displayName formats a person as "First L. @username".
func displayName(username, first, last string) string {
	if u, ok := ukrainian[username]; ok {
		first, last = u[0], u[1]
	}
	name := first
	// half of a flag emoji or a lone symbol makes no initial
	if initial := []rune(last); len(initial) > 0 && (unicode.IsLetter(initial[0]) || unicode.IsDigit(initial[0])) {
		name += " " + string(initial[0]) + "."
	}
	if username != "" {
		name += " @" + username
	}
	return name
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
	Channels []struct {
		ID      int     `json:"id"`
		Name    string  `json:"name"`
		Percent float64 `json:"percent"`
	} `json:"channels"`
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

// person holds the year of one member of the chat.
type person struct {
	Name     string   `json:"name"`
	Messages int      `json:"messages"`
	Given    int      `json:"given"`
	Received int      `json:"received"`
	Emoji    [][2]any `json:"emoji"`    // the most received ones
	Channels [][2]any `json:"channels"` // where they wrote the most, with message counts
}

type pageData struct {
	AsOf     int64    `json:"asOf"`    // Unix time of the newest message
	Members  int      `json:"members"` // wrote or joined during the year
	Authors  int      `json:"authors"` // people who wrote, without bots
	Channels [][2]any `json:"channels"`
	PeakHour [2]int   `json:"peakHour"` // Kyiv hour and its message count
	Top      [][2]any `json:"top"`      // most active authors
	Reacted  [][2]any `json:"reacted"`  // people with the most reactions received
	Reactors [][2]any `json:"reactors"` // people who reacted to others' messages the most
	People   []person `json:"people"`
	Days     [][2]int `json:"days"` // message count and ID of the message to open
	Spikes   []spike  `json:"spikes"`
	Talks    []talk   `json:"talks"`
	Topics   [][3]any `json:"topics"`
	AI       [][2]any `json:"ai"`
	Langs    [][2]any `json:"langs"`
}

type day struct {
	count, firstID int
}

type activity struct {
	days     map[string]day
	hours    [24]int
	members  int
	total    int
	unsigned int                       // messages with no user sender
	received map[string]int            // reactions by sender ID
	given    map[string]int            // reactions to others by reactor ID
	last     int64                     // Unix time of the newest message
	written  map[string]int            // messages by sender ID
	emoji    map[string]map[string]int // received reactions by sender ID and emoji
	channels map[string]map[int]int    // messages by sender ID and channel ID
}

type user struct {
	ID        int64
	Username  string
	FirstName string
	LastName  string
	IsBot     bool
	IsDeleted bool
}

func main() {
	history := flag.String("history", "history_2026", "directory with the chat dump and "+statsFile)
	out := flag.String("out", "web/index.html", "output file")
	flag.Parse()

	if err := run(*history, *out); err != nil {
		slog.Error("cannot build the page", "err", err)
		os.Exit(1)
	}
}

func run(history, out string) error {
	gopher, err := os.ReadFile("web/gopher.txt")
	if err != nil {
		return err
	}
	review, err := renderReview(reviewFile)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(history, statsFile))
	if err != nil {
		return err
	}
	var st stats
	if err := json.Unmarshal(raw, &st); err != nil {
		return err
	}

	reactors, err := readReactions(filepath.Join(history, reactionsFile))
	if err != nil {
		return err
	}
	act, err := readActivity(filepath.Join(history, historyFile), reactors)
	if err != nil {
		return err
	}
	if act.total != st.Meta.TotalMessages {
		return fmt.Errorf("dump has %d messages, %s has %d", act.total, statsFile, st.Meta.TotalMessages)
	}

	data, err := newPageData(st, act.days)
	if err != nil {
		return err
	}
	data.Members = act.members
	data.AsOf = act.last
	top, names, err := readSenders(filepath.Join(history, sendersFile), act.total-act.unsigned)
	if err != nil {
		return err
	}
	users, err := readUsers(filepath.Join(history, usersFile))
	if err != nil {
		return err
	}
	for id, u := range users {
		if _, ok := names[id]; !ok {
			names[id] = u.name(id)
		}
	}
	for id := range act.written {
		// ID 0 stands for messages sent on behalf of a chat
		if id != "0" && !users[id].IsBot {
			data.Authors++
		}
	}
	channels := make(map[int]string)
	for _, c := range st.Channels {
		channels[c.ID] = c.Name
	}
	data.People = newPeople(act, users, names, channels)
	data.Top = top
	data.Reacted = topPeople(act.received, names, maxReacted)
	data.Reactors = topPeople(act.given, names, maxReactors)
	peak := slices.Max(act.hours[:])
	data.PeakHour = [2]int{slices.Index(act.hours[:], peak), peak}
	// escaping makes the result safe inside a script element
	encoded, err := json.Marshal(data, jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	if err != nil {
		return err
	}
	return os.WriteFile(out, []byte(strings.NewReplacer(placeholder, string(encoded), gopherPlaceholder, html.EscapeString(string(gopher)), "__REVIEW__", review).Replace(page)), 0o644)
}

// topPeople returns the names with the highest counts.
func topPeople(counts map[string]int, names map[string]string, limit int) [][2]any {
	var top [][2]any
	for _, r := range ranked(counts) {
		id := r[0].(string)
		// messages sent on behalf of a chat have no user
		if id == "0" {
			continue
		}
		// those who never wrote have no name in the senders file
		name := cmp.Or(names[id], unknownName)
		if top = append(top, [2]any{name, r[1]}); len(top) == limit {
			break
		}
	}
	return top
}

// message quotes, their image previews, page breaks for print and IDs of deleted users must not get into the page
var (
	quoted  = regexp.MustCompile(`(?m)^(>|!\[|<div ).*\n?`)
	deleted = regexp.MustCompile(`Deleted account #\d+`)
	chatID  = regexp.MustCompile(` \(#\d+\)`)
	// links to deleted messages and to the old handles of members lead nowhere
	goneLink = regexp.MustCompile(`\[([^\]]+)\]\(https://t\.me/(?:baibula|nnn_000_111|odelz67|osokorki_lord|tgphx777|golang_ua_official/(?:77322|91482))\)`)
)

func renderReview(path string) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	src = quoted.ReplaceAll(src, nil)
	src = deleted.ReplaceAll(src, []byte(deletedName))
	src = chatID.ReplaceAll(src, nil)
	src = goneLink.ReplaceAll(src, []byte("$1"))
	return markdown.ToHTML(string(src)), nil
}

func (u user) name(id string) string {
	if u.IsDeleted {
		return cmp.Or(restored[id], deletedName)
	}
	return displayName(u.Username, u.FirstName, u.LastName)
}

// decodeLines reads a JSON Lines file.
func decodeLines[T any](path string) ([]T, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var values []T
	for dec := jsontext.NewDecoder(bytes.NewReader(raw)); ; {
		var v T
		if err := json.UnmarshalDecode(dec, &v); errors.Is(err, io.EOF) {
			return values, nil
		} else if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
}

// readUsers returns user records by ID, the last record for an ID wins.
func readUsers(path string) (map[string]user, error) {
	records, err := decodeLines[user](path)
	if err != nil {
		return nil, err
	}
	users := make(map[string]user)
	for _, u := range records {
		users[strconv.FormatInt(u.ID, 10)] = u
	}
	return users, nil
}

// readReactions returns the IDs of users who reacted to a message, once per reaction.
func readReactions(path string) (map[int][]string, error) {
	records, err := decodeLines[struct {
		ID        int `json:"msg_id"`
		Reactions []struct {
			UserID string `json:"user_id"`
		} `json:"reactions"`
	}](path)
	if err != nil {
		return nil, err
	}
	reactors := make(map[int][]string)
	for _, r := range records {
		ids := make([]string, len(r.Reactions))
		for i, x := range r.Reactions {
			ids[i] = x.UserID
		}
		reactors[r.ID] = ids
	}
	return reactors, nil
}

// newPeople returns everyone who wrote or reacted enough, ordered by name.
// Bots and deleted accounts are skipped unless restored by hand.
func newPeople(act activity, users map[string]user, names map[string]string, channels map[int]string) []person {
	ids := slices.Collect(maps.Keys(act.written))
	for id, n := range act.given {
		if act.written[id] == 0 && n >= minReactions {
			ids = append(ids, id)
		}
	}
	var people []person
	for _, id := range ids {
		name := names[id]
		// ID 0 stands for messages sent on behalf of a chat
		if id == "0" || name == "" || name == deletedName || users[id].IsBot {
			continue
		}
		p := person{Name: name, Messages: act.written[id], Given: act.given[id], Received: act.received[id]}
		p.Emoji = ranked(act.emoji[id])
		p.Emoji = p.Emoji[:min(maxEmoji, len(p.Emoji))]
		favorite := make(map[string]int)
		for channel, n := range act.channels[id] {
			favorite[channels[channel]] = n
		}
		p.Channels = ranked(favorite)
		p.Channels = p.Channels[:min(maxFavorite, len(p.Channels))]
		people = append(people, p)
	}
	slices.SortFunc(people, func(a, b person) int { return cmp.Compare(a.Name, b.Name) })
	return people
}

// readSenders returns the most active authors and the names of all senders by ID.
// It expects the file to be sorted by message count, and the counts to add up to total.
func readSenders(path string, total int) ([][2]any, map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("%s is empty", path)
	}
	var top [][2]any
	var sum int
	names := make(map[string]string)
	// columns: id, username, first_name, last_name, is_bot, is_deleted, messages
	for _, r := range rows[1:] {
		name := user{Username: r[1], FirstName: r[2], LastName: r[3], IsDeleted: r[5] == "True"}.name(r[0])
		names[r[0]] = name
		n, err := strconv.Atoi(r[6])
		if err != nil {
			return nil, nil, err
		}
		sum += n
		if r[4] != "True" && len(top) < maxAuthors {
			top = append(top, [2]any{name, n})
		}
	}
	if sum != total {
		return nil, nil, fmt.Errorf("%s counts %d messages, the dump has %d", path, sum, total)
	}
	return top, names, nil
}

// readActivity aggregates the year's messages by Kyiv time.
// The reactors of a message replace the latest few that the dump lists.
func readActivity(path string, reactors map[int][]string) (activity, error) {
	var act activity
	loc, err := time.LoadLocation(timeZoneName)
	if err != nil {
		return act, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return act, err
	}

	type message struct {
		Type   string `json:"_"`
		ID     int    `json:"ID"`
		Date   int64  `json:"Date"`
		FromID struct {
			UserID int64 `json:"UserID,string"`
		} `json:"FromID"`
		ReplyTo struct {
			Top  int `json:"ReplyToTopID"`
			Root int `json:"ReplyToMsgID"`
		} `json:"ReplyTo"`
		Reactions struct {
			Results []struct {
				Count    int `json:"Count"`
				Reaction struct {
					Emoticon string `json:"Emoticon"` // empty for a custom emoji
				} `json:"Reaction"`
			} `json:"Results"`
			// only a few of the latest reactors are listed for a popular message
			RecentReactions []struct {
				PeerID struct {
					UserID int64 `json:"UserID"`
				} `json:"PeerID"`
			} `json:"RecentReactions"`
		} `json:"Reactions"`
	}
	var messages []message
	members := make(map[int64]bool)
	for dec := jsontext.NewDecoder(bytes.NewReader(raw)); ; {
		var m message
		if err := json.UnmarshalDecode(dec, &m); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return act, err
		}
		if time.Unix(m.Date, 0).In(loc).Year() != year {
			continue
		}
		// service messages count too: joining makes a member
		if m.FromID.UserID != 0 {
			members[m.FromID.UserID] = true
		}
		if m.Type == "TL_message" {
			messages = append(messages, m)
		}
	}
	slices.SortFunc(messages, func(a, b message) int {
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(a.ID, b.ID))
	})

	act.days = make(map[string]day)
	act.received = make(map[string]int)
	act.given = make(map[string]int)
	act.written = make(map[string]int)
	act.emoji = make(map[string]map[string]int)
	act.channels = make(map[string]map[int]int)
	for _, m := range messages {
		t := time.Unix(m.Date, 0).In(loc)
		act.hours[t.Hour()]++
		key := t.Format(dateLayout)
		d := act.days[key]
		if d.count == 0 {
			d.firstID = m.ID
		}
		d.count++
		act.days[key] = d

		if m.FromID.UserID == 0 {
			act.unsigned++
		}
		sender := strconv.FormatInt(m.FromID.UserID, 10)
		act.written[sender]++
		if act.channels[sender] == nil {
			act.channels[sender] = make(map[int]int)
			act.emoji[sender] = make(map[string]int)
		}
		// a reply names the channel in ReplyToTopID, other messages in ReplyToMsgID
		act.channels[sender][cmp.Or(m.ReplyTo.Top, m.ReplyTo.Root)]++
		for _, r := range m.Reactions.Results {
			act.received[sender] += r.Count
			if e := r.Reaction.Emoticon; e != "" {
				act.emoji[sender][e] += r.Count
			}
		}
		ids, ok := reactors[m.ID]
		if !ok {
			for _, r := range m.Reactions.RecentReactions {
				ids = append(ids, strconv.FormatInt(r.PeerID.UserID, 10))
			}
		}
		for _, id := range ids {
			if id != "0" && id != sender {
				act.given[id]++
			}
		}
	}
	act.members, act.total = len(members), len(messages)
	if len(messages) > 0 {
		act.last = messages[len(messages)-1].Date
	}
	return act, nil
}

func newPageData(st stats, days map[string]day) (pageData, error) {
	var data pageData

	for _, c := range st.Channels[:min(maxChannels, len(st.Channels))] {
		data.Channels = append(data.Channels, [2]any{c.Name, c.Percent})
	}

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
			if s, ok := manual[date]; ok {
				id = s.ID
			} else if c, ok := best[date]; ok {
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
