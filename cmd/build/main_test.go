package main

import (
	"os"
	"strings"
	"testing"
)

func TestRenderReview(t *testing.T) {
	review, err := renderReview("../../" + reviewFile)
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile("../../web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if review == "" || !strings.Contains(string(index), review) {
		t.Error("web/index.html does not contain the rendered " + reviewFile + ": rebuild the page")
	}
}
