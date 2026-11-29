package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Field kinds select the value validation used before a frame is written.
type fieldKind uint8

const (
	kindText fieldKind = iota
	kindNumeric
	kindYear4
	kindTimestamp
	kindCopyright
	kindISRC
	kindInitialKey
)

var (
	digitsRE    = regexp.MustCompile(`^[0-9]+$`)
	year4RE     = regexp.MustCompile(`^[0-9]{4}$`)
	timestampRE = regexp.MustCompile(`^([0-9]{4})(-(0[1-9]|1[0-2])(-(0[1-9]|[12][0-9]|3[01])(T([01][0-9]|2[0-3])(:([0-5][0-9])(:([0-5][0-9]))?)?)?)?)?$`)
	keyRE       = regexp.MustCompile(`^([A-G][b#]?m?|o)$`)
	languageRE  = regexp.MustCompile(`^[A-Za-z]{3}$`)
)

// TextEntry is a user-defined text frame (TXXX).
type TextEntry struct {
	Description string `json:"description"`
	Value       string `json:"value"`
}

// LocalizedEntry is a COMMENT or USLT frame with an explicit language and descriptor.
type LocalizedEntry struct {
	Language    string `json:"language"`
	Description string `json:"description"`
	Text        string `json:"text"`
}

// TermsEntry is a terms-of-use frame (USER).
type TermsEntry struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

// URL kinds map to the purpose-specific W frames. "custom" maps to WXXX.
const (
	urlKindArtist      = "artist"       // WOAR
	urlKindCommercial  = "commercial"   // WCOM
	urlKindCopyright   = "copyright"    // WCOP
	urlKindAudioFile   = "audio_file"   // WOAF
	urlKindAudioSource = "audio_source" // WOAS
	urlKindRadio       = "radio"        // WORS
	urlKindPayment     = "payment"      // WPAY
	urlKindPublisher   = "publisher"    // WPUB
	urlKindCustom      = "custom"       // WXXX
)

// URL frames in the order used when reading and writing.
var urlFrames = []struct {
	Kind string
	ID   string
}{
	{urlKindArtist, "WOAR"},
	{urlKindCommercial, "WCOM"},
	{urlKindCopyright, "WCOP"},
	{urlKindAudioFile, "WOAF"},
	{urlKindAudioSource, "WOAS"},
	{urlKindRadio, "WORS"},
	{urlKindPayment, "WPAY"},
	{urlKindPublisher, "WPUB"},
	{urlKindCustom, "WXXX"},
}

// URLEntry is one URL frame. Description is required only for "custom".
type URLEntry struct {
	Kind        string `json:"kind"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

// FieldSpec describes one scalar ID3 text field.
type FieldSpec struct {
	Name string
	V3   string // empty means the frame does not exist in ID3v2.3
	V4   string
	Kind fieldKind
	Get  func(*FileTags) string
	Set  func(*FileTags, string)
}

// FieldSpecs is the registry of scalar fields managed by id3_set. Each mapping
// cites the official frame section in docs/DECISIONS.md.
var FieldSpecs = []FieldSpec{
	{"content_group", "TIT1", "TIT1", kindText, func(t *FileTags) string { return t.ContentGroup }, func(t *FileTags, v string) { t.ContentGroup = v }},
	{"subtitle", "TIT3", "TIT3", kindText, func(t *FileTags) string { return t.Subtitle }, func(t *FileTags, v string) { t.Subtitle = v }},
	{"original_album", "TOAL", "TOAL", kindText, func(t *FileTags) string { return t.OriginalAlbum }, func(t *FileTags, v string) { t.OriginalAlbum = v }},
	{"set_subtitle", "", "TSST", kindText, func(t *FileTags) string { return t.SetSubtitle }, func(t *FileTags, v string) { t.SetSubtitle = v }},
	{"original_artist", "TOPE", "TOPE", kindText, func(t *FileTags) string { return t.OriginalArtist }, func(t *FileTags, v string) { t.OriginalArtist = v }},
	{"lyricist", "TEXT", "TEXT", kindText, func(t *FileTags) string { return t.Lyricist }, func(t *FileTags, v string) { t.Lyricist = v }},
	{"original_lyricist", "TOLY", "TOLY", kindText, func(t *FileTags) string { return t.OriginalLyricist }, func(t *FileTags, v string) { t.OriginalLyricist = v }},
	{"conductor", "TPE3", "TPE3", kindText, func(t *FileTags) string { return t.Conductor }, func(t *FileTags, v string) { t.Conductor = v }},
	{"remixer", "TPE4", "TPE4", kindText, func(t *FileTags) string { return t.Remixer }, func(t *FileTags, v string) { t.Remixer = v }},
	{"encoded_by", "TENC", "TENC", kindText, func(t *FileTags) string { return t.EncodedBy }, func(t *FileTags, v string) { t.EncodedBy = v }},
	{"length", "TLEN", "TLEN", kindNumeric, func(t *FileTags) string { return t.Length }, func(t *FileTags, v string) { t.Length = v }},
	{"playlist_delay", "TDLY", "TDLY", kindNumeric, func(t *FileTags) string { return t.PlaylistDelay }, func(t *FileTags, v string) { t.PlaylistDelay = v }},
	{"bpm", "TBPM", "TBPM", kindNumeric, func(t *FileTags) string { return t.BPM }, func(t *FileTags, v string) { t.BPM = v }},
	{"initial_key", "TKEY", "TKEY", kindInitialKey, func(t *FileTags) string { return t.InitialKey }, func(t *FileTags, v string) { t.InitialKey = v }},
	{"isrc", "TSRC", "TSRC", kindISRC, func(t *FileTags) string { return t.ISRC }, func(t *FileTags, v string) { t.ISRC = v }},
	{"file_type", "TFLT", "TFLT", kindText, func(t *FileTags) string { return t.FileType }, func(t *FileTags, v string) { t.FileType = v }},
	{"media_type", "TMED", "TMED", kindText, func(t *FileTags) string { return t.MediaType }, func(t *FileTags, v string) { t.MediaType = v }},
	{"mood", "", "TMOO", kindText, func(t *FileTags) string { return t.Mood }, func(t *FileTags, v string) { t.Mood = v }},
	{"sort_album", "", "TSOA", kindText, func(t *FileTags) string { return t.SortAlbum }, func(t *FileTags, v string) { t.SortAlbum = v }},
	{"sort_performer", "", "TSOP", kindText, func(t *FileTags) string { return t.SortPerformer }, func(t *FileTags, v string) { t.SortPerformer = v }},
	{"sort_title", "", "TSOT", kindText, func(t *FileTags) string { return t.SortTitle }, func(t *FileTags, v string) { t.SortTitle = v }},
	{"copyright", "TCOP", "TCOP", kindCopyright, func(t *FileTags) string { return t.Copyright }, func(t *FileTags, v string) { t.Copyright = v }},
	{"produced_notice", "", "TPRO", kindCopyright, func(t *FileTags) string { return t.ProducedNotice }, func(t *FileTags, v string) { t.ProducedNotice = v }},
	{"publisher", "TPUB", "TPUB", kindText, func(t *FileTags) string { return t.Publisher }, func(t *FileTags, v string) { t.Publisher = v }},
	{"file_owner", "TOWN", "TOWN", kindText, func(t *FileTags) string { return t.FileOwner }, func(t *FileTags, v string) { t.FileOwner = v }},
	{"radio_station", "TRSN", "TRSN", kindText, func(t *FileTags) string { return t.RadioStation }, func(t *FileTags, v string) { t.RadioStation = v }},
	{"radio_owner", "TRSO", "TRSO", kindText, func(t *FileTags) string { return t.RadioOwner }, func(t *FileTags, v string) { t.RadioOwner = v }},
	{"original_filename", "TOFN", "TOFN", kindText, func(t *FileTags) string { return t.OriginalFilename }, func(t *FileTags, v string) { t.OriginalFilename = v }},
	{"encoder_settings", "TSSE", "TSSE", kindText, func(t *FileTags) string { return t.EncoderSettings }, func(t *FileTags, v string) { t.EncoderSettings = v }},
	{"original_year", "TORY", "TDOR", kindYear4, func(t *FileTags) string { return t.OriginalYear }, func(t *FileTags, v string) { t.OriginalYear = v }},
	{"release_date", "", "TDRL", kindTimestamp, func(t *FileTags) string { return t.ReleaseDate }, func(t *FileTags, v string) { t.ReleaseDate = v }},
	{"encoding_date", "", "TDEN", kindTimestamp, func(t *FileTags) string { return t.EncodingDate }, func(t *FileTags, v string) { t.EncodingDate = v }},
	{"tagging_date", "", "TDTG", kindTimestamp, func(t *FileTags) string { return t.TaggingDate }, func(t *FileTags, v string) { t.TaggingDate = v }},
}

// FrameID returns the frame ID for a target tag version, or "" when the field
// has no legal target in that version.
func (s FieldSpec) FrameID(version byte) string {
	if version >= 4 {
		return s.V4
	}
	return s.V3
}

// ValidateField checks a value against the target version's frame rules.
func ValidateField(s FieldSpec, v string, version byte) error {
	if strings.ContainsRune(v, '\x00') || strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("%s: newlines and NUL not allowed", s.Name)
	}
	if utf8Len(v) > 512 {
		return fmt.Errorf("%s: longer than 512 characters", s.Name)
	}
	if v == "" {
		return nil
	}
	if s.FrameID(version) == "" {
		return fmt.Errorf("%s: requires ID3v2.4 (use force_version=4)", s.Name)
	}
	switch s.Kind {
	case kindNumeric:
		if !digitsRE.MatchString(v) {
			return fmt.Errorf("%s: expect numeric string, got %q", s.Name, v)
		}
	case kindYear4:
		if version < 4 && !year4RE.MatchString(v) {
			return fmt.Errorf("%s: ID3v2.3 expects YYYY, got %q", s.Name, v)
		}
		if version >= 4 && !timestampRE.MatchString(v) {
			return fmt.Errorf("%s: expect timestamp yyyy or yyyy-MM-ddTHH:mm:ss, got %q", s.Name, v)
		}
	case kindTimestamp:
		if !timestampRE.MatchString(v) {
			return fmt.Errorf("%s: expect timestamp yyyy or yyyy-MM-ddTHH:mm:ss, got %q", s.Name, v)
		}
	case kindCopyright:
		if len(v) < 5 || !year4RE.MatchString(v[:4]) || v[4] != ' ' {
			return fmt.Errorf("%s: must start with YYYY + space, got %q", s.Name, v)
		}
	case kindISRC:
		// The spec says an ISRC "should" be 12 characters; report, do not reject.
	case kindInitialKey:
		if !keyRE.MatchString(v) {
			return fmt.Errorf("%s: expect key like Dbm or o, got %q", s.Name, v)
		}
	}
	return nil
}

// ValidateTimestamp checks a v2.4 UTC timestamp: yyyy, yyyy-MM, yyyy-MM-dd,
// yyyy-MM-ddTHH, yyyy-MM-ddTHH:mm or yyyy-MM-ddTHH:mm:ss.
func ValidateTimestamp(name, v string) error {
	if v == "" || timestampRE.MatchString(v) {
		return nil
	}
	return fmt.Errorf("%s: expect timestamp yyyy or yyyy-MM-ddTHH:mm:ss, got %q", name, v)
}

// ValidateLanguage normalizes an ISO-639-2 alpha-3 language code.
func ValidateLanguage(v string) (string, error) {
	if !languageRE.MatchString(v) {
		return "", fmt.Errorf("language: expect three ISO-639-2 letters, got %q", v)
	}
	if strings.EqualFold(v, "xxx") {
		return "XXX", nil
	}
	return strings.ToLower(v), nil
}

// ValidateEntryText checks text stored in a localized frame, where newlines are allowed.
func ValidateEntryText(name, v string) error {
	if strings.ContainsRune(v, '\x00') {
		return fmt.Errorf("%s: NUL not allowed", name)
	}
	if utf8Len(v) > 2000 {
		return fmt.Errorf("%s: longer than 2000 characters", name)
	}
	return nil
}

// ValidateDescriptor checks a frame's short description, where newlines are not allowed.
func ValidateDescriptor(name, v string) error {
	if strings.ContainsRune(v, '\x00') || strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("%s: newlines and NUL not allowed in description", name)
	}
	if utf8Len(v) > 512 {
		return fmt.Errorf("%s: description longer than 512 characters", name)
	}
	return nil
}

// ValidateISO8859 checks that a URL can be stored as an ISO-8859-1 string.
func ValidateISO8859(name, v string) error {
	if strings.ContainsRune(v, '\x00') || strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("%s: newlines and NUL not allowed", name)
	}
	if utf8Len(v) > 2000 {
		return fmt.Errorf("%s: longer than 2000 characters", name)
	}
	for _, r := range v {
		if r > 0xFF {
			return fmt.Errorf("%s: URL must be ISO-8859-1 representable, got %q", name, v)
		}
	}
	return nil
}

// ValidateURLs enforces per-kind W frame rules and uniqueness.
func ValidateURLs(entries []URLEntry) error {
	seen := map[string]bool{}
	custom := map[string]bool{}
	for _, e := range entries {
		id, err := urlFrameID(e.Kind)
		if err != nil {
			return err
		}
		if err := ValidateISO8859(e.Kind, e.URL); err != nil {
			return err
		}
		if e.Kind == urlKindCustom {
			if e.Description == "" {
				return fmt.Errorf("urls: custom needs a description")
			}
			if err := ValidateDescriptor("urls.description", e.Description); err != nil {
				return err
			}
			if custom[e.Description] {
				return fmt.Errorf("urls: duplicate WXXX description %q", e.Description)
			}
			custom[e.Description] = true
			continue
		}
		if e.Description != "" {
			return fmt.Errorf("urls: description is only allowed for kind %q", urlKindCustom)
		}
		if id == "WOAR" || id == "WCOM" {
			key := id + "\x00" + e.URL
			if seen[key] {
				return fmt.Errorf("urls: duplicate %s content", id)
			}
			seen[key] = true
			continue
		}
		if seen[id] {
			return fmt.Errorf("urls: only one %s frame allowed", id)
		}
		seen[id] = true
	}
	return nil
}

// ValidateTextEntries enforces TXXX uniqueness by description.
func ValidateTextEntries(entries []TextEntry) error {
	seen := map[string]bool{}
	for _, e := range entries {
		if err := ValidateDescriptor("user_text.description", e.Description); err != nil {
			return err
		}
		if err := ValidateEntryText("user_text.value", e.Value); err != nil {
			return err
		}
		if seen[e.Description] {
			return fmt.Errorf("user_text: duplicate description %q", e.Description)
		}
		seen[e.Description] = true
	}
	return nil
}

// ValidateLocalizedEntries enforces (language, description) uniqueness.
func ValidateLocalizedEntries(name string, entries []LocalizedEntry) error {
	seen := map[string]bool{}
	for _, e := range entries {
		lang, err := ValidateLanguage(e.Language)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := ValidateDescriptor(name+".description", e.Description); err != nil {
			return err
		}
		if err := ValidateEntryText(name+".text", e.Text); err != nil {
			return err
		}
		key := lang + "\x00" + e.Description
		if seen[key] {
			return fmt.Errorf("%s: duplicate language/description %q/%q", name, lang, e.Description)
		}
		seen[key] = true
	}
	return nil
}

// ValidateTerms enforces USER uniqueness for the target version.
func ValidateTerms(entries []TermsEntry, version byte) error {
	seen := map[string]bool{}
	for _, e := range entries {
		lang, err := ValidateLanguage(e.Language)
		if err != nil {
			return fmt.Errorf("terms_of_use: %w", err)
		}
		if err := ValidateEntryText("terms_of_use.text", e.Text); err != nil {
			return err
		}
		if seen[lang] {
			return fmt.Errorf("terms_of_use: duplicate language %q", lang)
		}
		seen[lang] = true
	}
	if version < 4 && len(entries) > 1 {
		return fmt.Errorf("terms_of_use: ID3v2.3 allows only one USER frame")
	}
	return nil
}

// ValidateStringPairs enforces the even-length alternating pair format used
// by IPLS, TIPL and TMCL.
func ValidateStringPairs(name string, values []string) error {
	if len(values)%2 != 0 {
		return fmt.Errorf("%s: expect even number of alternating values", name)
	}
	for _, v := range values {
		if err := ValidateDescriptor(name, v); err != nil {
			return err
		}
	}
	return nil
}

// ValidateLanguageList applies the version-specific TLAN rules.
func ValidateLanguageList(values []string, version byte) error {
	if version < 4 && len(values) > 1 {
		return fmt.Errorf("languages: ID3v2.3 has no defined list separator; use one code")
	}
	for _, v := range values {
		if _, err := ValidateLanguage(v); err != nil {
			return fmt.Errorf("languages: %w", err)
		}
	}
	return nil
}

// normalizeLanguages returns normalized language codes in the same order.
func normalizeLanguages(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		lang, _ := ValidateLanguage(v)
		out = append(out, lang)
	}
	return out
}

// normalizeLocalized returns entries with normalized language codes.
func normalizeLocalized(entries []LocalizedEntry) []LocalizedEntry {
	out := make([]LocalizedEntry, 0, len(entries))
	for _, e := range entries {
		lang, _ := ValidateLanguage(e.Language)
		e.Language = lang
		out = append(out, e)
	}
	return out
}

// normalizeTerms returns entries with normalized language codes.
func normalizeTerms(entries []TermsEntry) []TermsEntry {
	out := make([]TermsEntry, 0, len(entries))
	for _, e := range entries {
		lang, _ := ValidateLanguage(e.Language)
		e.Language = lang
		out = append(out, e)
	}
	return out
}

func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
