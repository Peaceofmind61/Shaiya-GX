package proto

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// nameScripts are the writing systems accepted in character and guild names.
// A name uses only one of them, so look-alike letters cannot be mixed to
// impersonate another player; Japanese is the one that combines three.
var nameScripts = [][]*unicode.RangeTable{
	{unicode.Latin}, {unicode.Cyrillic}, {unicode.Greek}, {unicode.Armenian},
	{unicode.Georgian}, {unicode.Hebrew}, {unicode.Arabic},
	{unicode.Devanagari}, {unicode.Bengali}, {unicode.Gurmukhi},
	{unicode.Gujarati}, {unicode.Oriya}, {unicode.Tamil}, {unicode.Telugu},
	{unicode.Kannada}, {unicode.Malayalam}, {unicode.Sinhala}, {unicode.Thai},
	{unicode.Lao}, {unicode.Myanmar}, {unicode.Khmer}, {unicode.Ethiopic},
	{unicode.Hangul}, {unicode.Han, unicode.Hiragana, unicode.Katakana},
}

// CharacterNameLetters reports whether a character name has only digits and
// ordinary letters of one language: no spaces, symbols, emoji or decorative
// forms. It widens the original ASCII rule (0x5326ac). Length is checked by
// each caller.
func CharacterNameLetters(name string) bool {
	if !utf8.ValidString(name) || !norm.NFC.IsNormalString(name) {
		return false
	}
	script, marks, letter := -1, 0, false
	for _, r := range name {
		if r >= '0' && r <= '9' {
			letter = false
			continue
		}
		s := nameScript(r)
		if unicode.Is(unicode.M, r) {
			// Vowel signs and accents follow a letter, at most two of them.
			arabic := r >= 0x064B && r <= 0x0655
			if arabic {
				s = nameScript('ب')
			}
			if marks++; !letter || marks > 2 || s != script {
				return false
			}
			continue
		}
		if s < 0 || !unicode.IsLetter(r) || script >= 0 && s != script {
			return false
		}
		script, marks, letter = s, 0, true
	}
	return true
}

// nameScript returns the accepted writing system of r, or -1.
func nameScript(r rune) int {
	switch {
	case r == 'ー': // Japanese long vowel, shared between both kana
		r = 'ア'
	case r >= 0x17B4 && r <= 0x17B5: // invisible Khmer vowels
		return -1
	case unicode.Is(unicode.Latin, r):
		// Plain and accented letters only: no IPA, click or fullwidth forms.
		if !(r < 0x80 || r >= 0xC0 && r <= 0x24F && (r < 0x1C0 || r > 0x1CC) || r >= 0x1E00 && r <= 0x1EFF) {
			return -1
		}
	case unicode.Is(unicode.Hangul, r):
		// Syllables only: loose jamo include invisible fillers.
		if r < 0xAC00 || r > 0xD7A3 {
			return -1
		}
	case r != 0x0E33 && r != 0x0EB3 && !norm.NFKC.IsNormalString(string(r)):
		return -1 // presentation and compatibility forms
	}
	for i, tables := range nameScripts {
		if unicode.In(r, tables...) {
			return i
		}
	}
	return -1
}

// NameLength counts the characters of a name, for the minimum length.
func NameLength(name string) int { return utf8.RuneCountInString(name) }

// GuildNameLetters is the same rule with spaces allowed.
func GuildNameLetters(name string) bool {
	return CharacterNameLetters(strings.ReplaceAll(name, " ", ""))
}
