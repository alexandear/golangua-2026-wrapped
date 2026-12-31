package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPeople(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dump")
	// a message in channel 5, a reply in it and a message by the same author in channel 7
	dump := `{"_":"TL_message","ID":10,"Date":1767347000,"FromID":{"UserID":"1"},"ReplyTo":{"ReplyToMsgID":5},
"Reactions":{"Results":[{"Count":2,"Reaction":{"Emoticon":"👍"}},{"Count":1,"Reaction":{"DocumentID":"9"}}]}}
{"_":"TL_message","ID":11,"Date":1767347001,"FromID":{"UserID":"1"},"ReplyTo":{"ReplyToMsgID":10,"ReplyToTopID":5}}
{"_":"TL_message","ID":12,"Date":1767347002,"FromID":{"UserID":"1"},"ReplyTo":{"ReplyToMsgID":7}}
`
	if err := os.WriteFile(path, []byte(dump), 0o600); err != nil {
		t.Fatal(err)
	}
	// the author's own reaction does not count as given
	act, err := readActivity(path, map[int][]string{10: {"1", "2", "3"}})
	if err != nil {
		t.Fatal(err)
	}
	act.given["2"] = minReactions
	names := map[string]string{"1": "Author", "2": "Reader", "3": "Rare"}
	got := newPeople(act, nil, names, map[int]string{5: "flood", 7: "main()"})
	want := []person{
		{Name: "Author", Messages: 3, Received: 3, Emoji: [][2]any{{"👍", 2}}, Channels: [][2]any{{"flood", 2}, {"main()", 1}}},
		{Name: "Reader", Given: minReactions, Emoji: [][2]any{}, Channels: [][2]any{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
