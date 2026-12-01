package codec

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

//go:embed wordlist.txt
var rawWordlist string

const (
	WordCount      = 8192 // 2^13 -> 3 words = 39 bits (31 payload + 8 CRC)
	wordMask       = 0x1FFF
	maxPhraseBytes = 128
)

var (
	words     [WordCount]string
	wordIndex map[string]uint16
)

func init() {
	lines := strings.Split(strings.TrimSpace(rawWordlist), "\n")
	if len(lines) != WordCount {
		panic(fmt.Sprintf("codec: embedded wordlist has %d words, expected %d", len(lines), WordCount))
	}
	wordIndex = make(map[string]uint16, WordCount)
	for i, line := range lines {
		w := strings.TrimSpace(line)
		if len(w) < 4 || len(w) > 7 {
			panic(fmt.Sprintf("codec: word %q at index %d has invalid length %d", w, i, len(w)))
		}
		if _, exists := wordIndex[w]; exists {
			panic(fmt.Sprintf("codec: duplicate word %q in wordlist", w))
		}
		words[i] = w
		wordIndex[w] = uint16(i)
	}
}

// WordAt returns the dictionary word at index [0..8191].
func WordAt(idx uint16) (string, error) {
	if int(idx) >= WordCount {
		return "", fmt.Errorf("word index %d out of range", idx)
	}
	return words[idx], nil
}

// Encode serializes a State into a deterministic 3-word hyphenated mnemonic phrase.
func Encode(s State) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	payload31 := s.Pack()
	crc := CRC8(payload31)
	val := (uint64(payload31) << 8) | uint64(crc)

	idx0 := (val >> 26) & wordMask
	idx1 := (val >> 13) & wordMask
	idx2 := val & wordMask

	return words[idx0] + "-" + words[idx1] + "-" + words[idx2], nil
}

// MustEncode encodes a valid State and panics only if out of bounds.
func MustEncode(s State) string {
	p, err := Encode(s)
	if err != nil {
		panic(err)
	}
	return p
}

// Decode parses a 3-word phrase, validates the CRC-8 checksum, and returns the State.
func Decode(phrase string) (State, error) {
	if len(phrase) > maxPhraseBytes {
		return State{}, errors.New("invalid phrase: input exceeds maximum length")
	}
	trimmed := strings.TrimSpace(strings.ToLower(phrase))
	if trimmed == "" {
		return State{}, errors.New("invalid phrase: empty input")
	}

	parts := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == '-' || r == '_' || unicode.IsSpace(r)
	})
	if len(parts) != 3 {
		return State{}, fmt.Errorf("invalid phrase: expected 3 words, got %d", len(parts))
	}

	var idxs [3]uint16
	for i, w := range parts {
		idx, ok := wordIndex[w]
		if !ok {
			return State{}, fmt.Errorf("invalid phrase: unknown word %q at position %d", w, i+1)
		}
		idxs[i] = idx
	}

	val := (uint64(idxs[0]) << 26) | (uint64(idxs[1]) << 13) | uint64(idxs[2])
	payload31 := uint32(val >> 8)
	gotCRC := uint8(val & 0xFF)
	wantCRC := CRC8(payload31)
	if gotCRC != wantCRC {
		return State{}, fmt.Errorf("invalid phrase: checksum mismatch (possible typo in %q)", trimmed)
	}

	st := Unpack(payload31)
	if err := st.Validate(); err != nil {
		return State{}, err
	}
	return st, nil
}
