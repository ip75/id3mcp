package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestFieldMappings(t *testing.T) {
	want := []struct {
		name   string
		v3, v4 string
	}{
		{"copyright", "TCOP", "TCOP"},
		{"original_year", "TORY", "TDOR"},
		{"release_date", "", "TDRL"},
		{"set_subtitle", "", "TSST"},
		{"mood", "", "TMOO"},
		{"bpm", "TBPM", "TBPM"},
	}
	byName := map[string]FieldSpec{}
	for _, s := range FieldSpecs {
		byName[s.Name] = s
	}
	for _, w := range want {
		s, ok := byName[w.name]
		if !ok {
			t.Fatalf("missing field %q", w.name)
		}
		if s.V3 != w.v3 || s.V4 != w.v4 {
			t.Errorf("%s: got %s/%s, want %s/%s", w.name, s.V3, s.V4, w.v3, w.v4)
		}
	}
}

func TestNewFieldValidation(t *testing.T) {
	copyr := FieldSpec{Name: "copyright", Kind: kindCopyright, V3: "TCOP", V4: "TCOP"}
	tests := []struct {
		name    string
		spec    FieldSpec
		value   string
		version byte
		wantErr bool
	}{
		{"copyright valid", copyr, "2026 Студия БВГМ(с)", 3, false},
		{"copyright without year", copyr, "Студия БВГМ(с)", 3, true},
		{"copyright short", copyr, "202", 3, true},
		{"v24-only on v23", FieldSpec{Name: "mood", V4: "TMOO"}, "calm", 3, true},
		{"numeric bad", FieldSpec{Name: "bpm", Kind: kindNumeric, V3: "TBPM", V4: "TBPM"}, "fast", 3, true},
		{"numeric ok", FieldSpec{Name: "bpm", Kind: kindNumeric, V3: "TBPM", V4: "TBPM"}, "120", 3, false},
		{"key bad", FieldSpec{Name: "initial_key", Kind: kindInitialKey, V3: "TKEY", V4: "TKEY"}, "H", 3, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateField(tc.spec, tc.value, tc.version)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
	if err := ValidateTimestamp("recording_date", "1956-05-06T12:30:00"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTimestamp("recording_date", "1956-13-06"); err == nil {
		t.Fatal("invalid month accepted")
	}
}

func TestURLAliasV23(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alias.mp3")
	if err := os.WriteFile(path, []byte("audio-bytes-padding!!"), 0o644); err != nil {
		t.Fatal(err)
	}
	url := "https://goswami.ru"
	res, err := applyEdit(path, Patch{URL: &url}, editOpt{Confirm: true, DefaultVersion: 3, StripV1: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err := readTags(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []URLEntry{{Kind: urlKindArtist, URL: url}}
	if !res.Wrote || !reflect.DeepEqual(got.URLs, want) || got.Version != 3 {
		t.Fatalf("res=%+v got=%+v", res, got)
	}
}

func TestV23ListAndDateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v23.mp3")
	if err := os.WriteFile(path, []byte("audio-bytes-padding!!"), 0o644); err != nil {
		t.Fatal(err)
	}
	people := []string{"producer", "Иван", "engineer", "Пётр"}
	date := "1956-05-06T12:30:00"
	res, err := applyEdit(path, Patch{InvolvedPeople: people, RecordingDate: &date},
		editOpt{Confirm: true, DefaultVersion: 3, StripV1: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Wrote {
		t.Fatal("no write")
	}
	if !slices.Contains(res.Losses, "recording_date: seconds are not representable in ID3v2.3") {
		t.Fatalf("losses: %v", res.Losses)
	}
	got, err := readTags(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.InvolvedPeople, people) {
		t.Fatalf("involved_people: %+v", got.InvolvedPeople)
	}
	if got.RecordingDate != "1956-05-06T12:30" {
		t.Fatalf("recording_date: %q", got.RecordingDate)
	}
}

func TestYearChangeOnTaggedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "year.mp3")
	if err := os.WriteFile(path, []byte("audio-bytes-padding!!"), 0o644); err != nil {
		t.Fatal(err)
	}
	first := "1956"
	if _, err := applyEdit(path, Patch{Year: &first},
		editOpt{Confirm: true, DefaultVersion: 3, StripV1: true}); err != nil {
		t.Fatal(err)
	}
	next := "1957"
	if _, err := applyEdit(path, Patch{Year: &next},
		editOpt{Confirm: true, DefaultVersion: 3, StripV1: true}); err != nil {
		t.Fatal(err)
	}
	got, err := readTags(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Year != next {
		t.Fatalf("year: %q", got.Year)
	}
}

func TestURLAliasKeepsOtherKinds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.mp3")
	if err := os.WriteFile(path, []byte("audio-bytes-padding!!"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries := []URLEntry{
		{Kind: urlKindArtist, URL: "https://old.ru"},
		{Kind: urlKindPublisher, URL: "https://publisher.ru"},
	}
	if _, err := applyEdit(path, Patch{URLs: entries},
		editOpt{Confirm: true, DefaultVersion: 3, StripV1: true}); err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := applyEdit(path, Patch{URL: &empty},
		editOpt{Confirm: true, DefaultVersion: 3, StripV1: true}); err != nil {
		t.Fatal(err)
	}
	got, err := readTags(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []URLEntry{{Kind: urlKindPublisher, URL: "https://publisher.ru"}}
	if !reflect.DeepEqual(got.URLs, want) {
		t.Fatalf("urls: %+v", got.URLs)
	}
}

func TestExtendedFieldsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ext.mp3")
	if err := os.WriteFile(path, []byte("audio-bytes-padding!!"), 0o644); err != nil {
		t.Fatal(err)
	}

	copyright := "2026 Студия БВГМ(с)"
	originalYear := "1956"
	releaseDate := "1956-01-01"
	recordingDate := "1956-05-06T12:30:00"
	langs := []string{"rus", "eng"}
	people := []string{"producer", "Иван", "engineer", "Пётр"}
	musicians := []string{"guitar", "Анна"}
	urls := []URLEntry{
		{Kind: urlKindArtist, URL: "https://goswami.ru"},
		{Kind: urlKindCustom, Description: "Site", URL: "https://goswami.ru/info"},
	}
	patch := Patch{
		Copyright:       &copyright,
		OriginalYear:    &originalYear,
		ReleaseDate:     &releaseDate,
		RecordingDate:   &recordingDate,
		Languages:       langs,
		InvolvedPeople:  people,
		MusicianCredits: musicians,
		URLs:            urls,
		UserText:        []TextEntry{{Description: "Barcode", Value: "1234567890123"}},
		Comments:        []LocalizedEntry{{Language: "RUS", Description: "", Text: "Привет\nмир"}},
		Lyrics:          []LocalizedEntry{{Language: "eng", Description: "", Text: "line1\nline2"}},
		TermsOfUse:      []TermsEntry{{Language: "RUS", Text: "Условия"}},
	}

	// The MCP path copies fileEdit into Patch by JSON name; verify it too.
	edit := fileEdit{Path: "ext.mp3", Copyright: &copyright, URLs: urls, Languages: langs}
	var copied Patch
	if err := copyPatchFields(edit, &copied); err != nil {
		t.Fatal(err)
	}
	if copied.URLs == nil || !reflect.DeepEqual(copied.URLs, urls) || !reflect.DeepEqual(copied.Languages, langs) {
		t.Fatalf("copyPatchFields lost data: %+v", copied)
	}

	res, err := applyEdit(path, patch, editOpt{Confirm: true, ForceVersion: 4, StripV1: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Wrote {
		t.Fatalf("write did not happen: %+v", res)
	}
	got, err := readTags(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Copyright != copyright || got.OriginalYear != originalYear || got.ReleaseDate != releaseDate {
		t.Fatalf("scalars: %+v", got)
	}
	if got.RecordingDate != recordingDate {
		t.Fatalf("recording_date: %q", got.RecordingDate)
	}
	if !reflect.DeepEqual(got.Languages, langs) || !reflect.DeepEqual(got.InvolvedPeople, people) ||
		!reflect.DeepEqual(got.MusicianCredits, musicians) {
		t.Fatalf("lists: %+v", got)
	}
	if !reflect.DeepEqual(got.URLs, urls) {
		t.Fatalf("urls: %+v", got.URLs)
	}
	if len(got.UserText) != 1 || got.UserText[0].Value != "1234567890123" {
		t.Fatalf("user_text: %+v", got.UserText)
	}
	if len(got.Comments) != 1 || got.Comments[0].Language != "rus" ||
		got.Comments[0].Text != "Привет\nмир" {
		t.Fatalf("comments: %+v", got.Comments)
	}
	if len(got.Lyrics) != 1 || got.Lyrics[0].Text != "line1\nline2" {
		t.Fatalf("lyrics: %+v", got.Lyrics)
	}
	if len(got.TermsOfUse) != 1 || got.TermsOfUse[0].Language != "rus" ||
		got.TermsOfUse[0].Text != "Условия" {
		t.Fatalf("terms_of_use: %+v", got.TermsOfUse)
	}
	if !slices.Contains(res.Changed, "copyright") {
		t.Fatalf("changed: %v", res.Changed)
	}
}
