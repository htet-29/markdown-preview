package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/net/html"
)

const (
	inputFile  = "./testdata/test1.md"
	goldenFile = "./testdata/test1.md.html"
)

func TestParseContent(t *testing.T) {
	input, err := os.ReadFile(inputFile)
	if err != nil {
		t.Fatal(err)
	}

	result, err := parseContent(input, inputFile, "")
	if err != nil {
		t.Fatal(err)
	}

	expected, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}

	got := canoncialHTML(t, string(result))
	want := canoncialHTML(t, string(expected))

	if diff := cmp.Diff(want, got); diff != "" {
		t.Logf("expectd\n%s\n", expected)
		t.Logf("got\n%s\n", got)
		t.Errorf("parseContent() mismatch (-want +got):\n%s", diff)
	}
}

func TestRun(t *testing.T) {
	var mockStdOut bytes.Buffer

	if err := run(inputFile, "", &mockStdOut, true); err != nil {
		t.Fatal(err)
	}

	resultFile := strings.TrimSpace(mockStdOut.String())

	result, err := os.ReadFile(resultFile)
	if err != nil {
		t.Fatal(err)
	}

	expected, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}

	got := canoncialHTML(t, string(result))
	want := canoncialHTML(t, string(expected))

	if diff := cmp.Diff(want, got); diff != "" {
		t.Logf("golden:\n%s\n", expected)
		t.Logf("result:\n%s\n", result)
		t.Errorf("Result content does not match golden file: %s", diff)
	}

	os.Remove(resultFile)
}

func canoncialHTML(t *testing.T, raw string) string {
	t.Helper()

	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("failed to parse HTML: %v\n", err)
	}

	var clean func(*html.Node)
	clean = func(n *html.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Type == html.TextNode {
				c.Data = strings.TrimSpace(c.Data)
				if c.Data == "" {
					n.RemoveChild(c)
				}
			} else {
				clean(c)
			}
			c = next
		}
	}
	clean(doc)

	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err != nil {
		t.Fatalf("failed to render HTML: %v", err)
	}
	return buf.String()
}
