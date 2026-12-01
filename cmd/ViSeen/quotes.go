package main

import (
	_ "embed"
	"math/rand"
	"strings"
	"time"
)

//go:embed vision_quotes.txt
var rawVisionQuotes string

// VisionQuote is a classic quotation about clarity of vision and perception.
type VisionQuote struct {
	Text   string
	Author string
}

// VisionQuotes is parsed from the embedded vision_quotes.txt dictionary.
var VisionQuotes []VisionQuote

func init() {
	for _, line := range strings.Split(rawVisionQuotes, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		parts := strings.SplitN(trimmed, "|", 2)
		if len(parts) != 2 {
			continue
		}
		text := strings.TrimSpace(parts[0])
		author := strings.TrimSpace(parts[1])
		if text != "" && author != "" {
			VisionQuotes = append(VisionQuotes, VisionQuote{Text: text, Author: author})
		}
	}
	if len(VisionQuotes) == 0 {
		VisionQuotes = []VisionQuote{
			{Text: "The question is not what you look at, but what you see.", Author: "Henry David Thoreau"},
		}
	}
}

func randomVisionQuote() VisionQuote {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return VisionQuotes[rng.Intn(len(VisionQuotes))]
}

// wrapText wraps text at word boundaries to at most maxWidth characters per line.
func wrapText(text string, maxWidth int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if len(cur)+1+len(w) <= maxWidth {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	lines = append(lines, cur)
	return lines
}
