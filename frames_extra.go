package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"

	"github.com/bogem/id3v2/v2"
)

// encodeFrameText encodes a UTF-8 string with an ID3v2 encoding byte. Values
// are limited to the tool's writers: v2.3 uses encoding 1, v2.4 uses encoding 3.
func encodeFrameText(s string, enc byte) []byte {
	switch enc {
	case 0:
		out := make([]byte, 0, len(s))
		for _, r := range s {
			if r <= 0xFF {
				out = append(out, byte(r))
			} else {
				out = append(out, '?')
			}
		}
		return out
	case 2:
		units := utf16.Encode([]rune(s))
		out := make([]byte, 0, 2*len(units))
		for _, u := range units {
			out = append(out, byte(u>>8), byte(u))
		}
		return out
	case 1:
		out := []byte{0xFF, 0xFE}
		units := utf16.Encode([]rune(s))
		for _, u := range units {
			out = append(out, byte(u), byte(u>>8))
		}
		return out
	default:
		return []byte(s)
	}
}

// encodeFrameUnits encodes text without a BOM, for use once per string in a
// multi-string frame where the BOM appears only at the start of the frame.
func encodeFrameUnits(s string, enc byte) []byte {
	switch enc {
	case 1, 2:
		units := utf16.Encode([]rune(s))
		out := make([]byte, 0, 2*len(units))
		for _, u := range units {
			if enc == 1 {
				out = append(out, byte(u), byte(u>>8))
			} else {
				out = append(out, byte(u>>8), byte(u))
			}
		}
		return out
	default:
		return encodeFrameText(s, enc)
	}
}

// frameTerminator returns the terminator bytes for an ID3v2 encoding byte.
func frameTerminator(enc byte) []byte {
	if enc == 1 || enc == 2 {
		return []byte{0, 0}
	}
	return []byte{0}
}

// decodeFrameText decodes a frame string with an ID3v2 encoding byte.
func decodeFrameText(raw []byte, enc byte) string {
	switch enc {
	case 1, 2:
		term := frameTerminator(enc)
		for bytes.HasSuffix(raw, term) {
			raw = raw[:len(raw)-len(term)]
		}
		if len(raw) < 2 {
			return ""
		}
		units := make([]uint16, 0, len(raw)/2)
		if enc == 1 {
			if bytes.Equal(raw[:2], []byte{0xFE, 0xFF}) {
				raw = raw[2:]
				for i := 0; i+1 < len(raw); i += 2 {
					units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
				}
			} else {
				if bytes.Equal(raw[:2], []byte{0xFF, 0xFE}) {
					raw = raw[2:]
				}
				for i := 0; i+1 < len(raw); i += 2 {
					units = append(units, uint16(raw[i])|uint16(raw[i+1])<<8)
				}
			}
		} else {
			for i := 0; i+1 < len(raw); i += 2 {
				units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
			}
		}
		return string(utf16.Decode(units))
	default:
		return string(bytes.TrimSuffix(raw, []byte{0}))
	}
}

// indexTerminator finds a terminator on a character boundary. A plain
// bytes.Index can match inside a UTF-16 character when its high byte is zero.
func indexTerminator(body []byte, enc byte) int {
	term := frameTerminator(enc)
	if len(term) == 2 {
		for i := 0; i+1 < len(body); i += 2 {
			if body[i] == term[0] && body[i+1] == term[1] {
				return i
			}
		}
		return -1
	}
	return bytes.IndexByte(body, term[0])
}

// splitTerminated splits a terminated encoded string from the rest of a frame body.
func splitTerminated(body []byte, enc byte) (string, []byte) {
	term := frameTerminator(enc)
	i := indexTerminator(body, enc)
	if i < 0 {
		return decodeFrameText(body, enc), nil
	}
	return decodeFrameText(body[:i], enc), body[i+len(term):]
}

// splitTextList splits a decoded v2.4 null-separated text list.
func splitTextList(v string) []string {
	parts := strings.Split(v, "\x00")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// rawFrame writes its body verbatim. It is used for frames the id3v2 library
// has no typed writer for (W***, WXXX, USER, IPLS, TIPL, TMCL).
type rawFrame struct {
	Body []byte
	UID  string
}

func (f rawFrame) Size() int { return len(f.Body) }

func (f rawFrame) UniqueIdentifier() string { return f.UID }

func (f rawFrame) WriteTo(w io.Writer) (int64, error) {
	n, err := w.Write(f.Body)
	return int64(n), err
}

// newRawFrame creates a raw frame with a body built from encoded parts.
func newRawFrame(uid string, parts ...[]byte) rawFrame {
	var body []byte
	for _, p := range parts {
		body = append(body, p...)
	}
	return rawFrame{Body: body, UID: uid}
}

// plainURLFrame builds a W frame body: an ISO-8859-1 URL with no encoding byte.
func plainURLFrame(url string) rawFrame {
	return newRawFrame(url, []byte(url))
}

// customURLFrame builds a WXXX body: encoding, terminated description, ISO URL.
func customURLFrame(description, url string, enc byte) rawFrame {
	desc := encodeFrameText(description, enc)
	body := newRawFrame(description,
		[]byte{enc}, desc, frameTerminator(enc), []byte(url))
	return body
}

// termsFrame builds a USER body: encoding, language, terminated text.
func termsFrame(language, text string, enc byte) rawFrame {
	return newRawFrame(language,
		[]byte{enc}, []byte(language), encodeFrameText(text, enc), frameTerminator(enc))
}

// stringListFrame builds an IPLS/TIPL/TMCL body: encoding, then each string
// terminated according to the encoding.
func stringListFrame(values []string, enc byte) rawFrame {
	parts := [][]byte{{enc}}
	if enc == 1 {
		parts = append(parts, []byte{0xFF, 0xFE})
	}
	for _, v := range values {
		parts = append(parts, encodeFrameUnits(v, enc), frameTerminator(enc))
	}
	return newRawFrame("list", parts...)
}

// readStringListFrame reads IPLS, which the library parses as an unknown frame.
func readStringListFrame(tag *id3v2.Tag, id string) []string {
	var out []string
	for _, f := range tag.GetFrames(id) {
		body, ok := unknownBody(f)
		if !ok || len(body) == 0 {
			continue
		}
		enc := body[0]
		rest := body[1:]
		for len(rest) > 0 {
			var s string
			s, rest = splitTerminated(rest, enc)
			out = append(out, s)
		}
	}
	return out
}

// unknownBody returns the raw body of a frame parsed by the library as unknown.
func unknownBody(f id3v2.Framer) ([]byte, bool) {
	u, ok := f.(id3v2.UnknownFrame)
	if !ok {
		return nil, false
	}
	return u.Body, true
}

// readTermsFrames reads USER frames. The library parses them as unknown frames.
func readTermsFrames(tag *id3v2.Tag) []TermsEntry {
	var out []TermsEntry
	for _, f := range tag.GetFrames("USER") {
		body, ok := unknownBody(f)
		if !ok || len(body) < 4 {
			continue
		}
		enc := body[0]
		lang := string(body[1:4])
		out = append(out, TermsEntry{Language: lang, Text: decodeFrameText(body[4:], enc)})
	}
	return out
}

// readURLFrames reads all managed W frames, including WXXX descriptions.
func readURLFrames(tag *id3v2.Tag) []URLEntry {
	var out []URLEntry
	for _, spec := range urlFrames {
		for _, f := range tag.GetFrames(spec.ID) {
			e := URLEntry{Kind: spec.Kind}
			if spec.ID == "WXXX" {
				body, ok := unknownBody(f)
				if !ok || len(body) == 0 {
					continue
				}
				enc := body[0]
				e.Description, body = splitTerminated(body[1:], enc)
				e.URL = string(body)
			} else if body, ok := unknownBody(f); ok {
				e.URL = string(body)
			} else {
				continue
			}
			out = append(out, e)
		}
	}
	return out
}

// urlFrameID maps a URL kind to its frame ID.
func urlFrameID(kind string) (string, error) {
	for _, spec := range urlFrames {
		if spec.Kind == kind {
			return spec.ID, nil
		}
	}
	return "", fmt.Errorf("urls: unknown kind %q", kind)
}
