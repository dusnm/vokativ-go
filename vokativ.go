// Copyright (C) 2026 Dušan Mitrović
// SPDX-License-Identifier: LGPL-3.0-only
//
// Derived from vokativ-js and Vokativ, MIT licensed; see NOTICE.

// Package vokativ declines Serbian personal names into the vocative case.
//
// It is a Go port of vokativ-js by Vuk Stanković, itself a port of the PHP
// library by Nemanja Avramović (https://github.com/avramovic/Vokativ).
// It should also work for Croatian, Bosnian and Montenegrin names.
package vokativ

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// rule rewrites a name ending in suffix, provided the name has at least minLen letters.
type rule struct {
	suffix, replacement string
	minLen              int
}

// rules are tried in order on the uppercase Latin nominative; the first match
// wins. A name no rule matches gets "E" appended (Dušan → Dušane).
var rules = []rule{
	{"TAR", "TRE", 0},   // Petar
	{"DAR", "DRE", 0},   // Aleksandar
	{"ICA", "ICE", 5},   // Milica, Ljubica, but not Mica, Cica
	{"CA", "CO", 0},     // Maca, Ceca
	{"SA", "SO", 0},     // Persa, Bosa
	{"OLAC", "OČE", 0},  // Kolac
	{"ALAC", "ALČE", 0}, // Znalac
	{"ILAC", "IOČE", 0}, // Mislilac
	{"ELAC", "EOČE", 0}, // Žetelac
	{"SAC", "ŠČE", 0},   // Pisac
	{"RAC", "RAČE", 0},  // Mudrac
	{"VAC", "VČE", 0},   // Valjevac
	{"ANJ", "NJU", 0},   // Sužanj
	{"GA", "GO", 0},     // Kavga
	{"ER", "ERU", 0},    // Feder
	{"KA", "KA", 5},     // Darinka, Milka, but not Raka, Mika
	{"IJA", "IJA", 0},   // Marija
	{"DJA", "DJA", 0},   // Pedja
	{"NJA", "NJA", 0},   // Sanja
	{"JA", "JO", 0},     // Maja
	{"VA", "VO", 0},     // Sava
	{"DA", "DO", 0},     // Dada
	{"BA", "BO", 0},     // Sloba
	{"KA", "KO", 0},     // Raka
	{"ARA", "ARO", 0},   // Dara
	{"ERA", "ERO", 0},   // Pera
	{"ORA", "ORO", 0},   // Bora
	{"K", "ČE", 0},      // Vuk
	{"G", "ŽE", 0},      // Predrag
	{"Ć", "ĆU", 0},      // Petrović
	{"Đ", "ĐU", 0},
	{"Č", "ČU", 0},
	{"Š", "ŠU", 0},
	{"Ž", "ŽU", 0}, // also covers DŽ
	{"J", "JU", 0}, // also covers LJ, NJ
	{"A", "A", 0},  // Vanja
	{"O", "O", 0},  // Marko
	{"E", "E", 0},  // Mile
	{"I", "I", 0},  // Miki
}

// azbuka pairs each uppercase Cyrillic letter with its Latin spelling.
var azbuka = [][2]string{
	{"А", "A"}, {"Б", "B"}, {"В", "V"}, {"Г", "G"}, {"Д", "D"}, {"Ђ", "Đ"},
	{"Е", "E"}, {"Ж", "Ž"}, {"З", "Z"}, {"И", "I"}, {"Ј", "J"}, {"К", "K"},
	{"Л", "L"}, {"Љ", "LJ"}, {"М", "M"}, {"Н", "N"}, {"Њ", "NJ"}, {"О", "O"},
	{"П", "P"}, {"Р", "R"}, {"С", "S"}, {"Т", "T"}, {"Ћ", "Ć"}, {"У", "U"},
	{"Ф", "F"}, {"Х", "H"}, {"Ц", "C"}, {"Ч", "Č"}, {"Џ", "DŽ"}, {"Ш", "Š"},
}

var (
	cyrillic   = map[rune]bool{}
	toLatin    *strings.Replacer
	toCyrillic *strings.Replacer // uppercase Latin only
)

func init() {
	var lat, digraphs, letters []string
	for _, p := range azbuka {
		c, l := p[0], p[1]
		lc, ll := strings.ToLower(c), strings.ToLower(l)

		r, _ := utf8.DecodeRuneInString(c)
		lr, _ := utf8.DecodeRuneInString(lc)
		cyrillic[r], cyrillic[lr] = true, true

		lat = append(lat, c, l, lc, ll)
		if utf8.RuneCountInString(l) > 1 {
			digraphs = append(digraphs, l, c)
		} else {
			letters = append(letters, l, c)
		}
	}

	toLatin = strings.NewReplacer(lat...)
	// The Replacer tries patterns in argument order, so the digraphs
	// LJ, NJ and DŽ must precede L, N and D.
	toCyrillic = strings.NewReplacer(append(digraphs, letters...)...)
}

func isCyrillic(s string) bool {
	for _, r := range s {
		if !cyrillic[r] {
			return false
		}
	}
	return true
}

// Vokativ returns name in the vocative case, capitalized, e.g. "Vuk" → "Vuče".
// A name written entirely in Cyrillic is returned in Cyrillic, any other in Latin.
func Vokativ(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	cyr := isCyrillic(name)
	name = strings.ToUpper(toLatin.Replace(name))

	vok, ok := exceptions[name]
	if !ok {
		vok = applyRules(name)
	}
	if cyr {
		vok = toCyrillic.Replace(vok)
	}

	return capitalize(vok)
}

// Gender selects how [FullName] declines a name.
type Gender int

const (
	Masculine Gender = iota
	Feminine
)

// FullName returns each word of name in the vocative case, e.g.
// "Dušan Mitrović" → "Dušane Mitroviću". Feminine words ending in a consonant,
// such as women's surnames, are indeclinable: "Dušica Mitrović" → "Dušice Mitrović".
func FullName(name string, g Gender) string {
	words := strings.Fields(name)
	for i, w := range words {
		if g == Feminine && !endsInVowel(w) {
			words[i] = capitalize(w)
		} else {
			words[i] = Vokativ(w)
		}
	}
	return strings.Join(words, " ")
}

func endsInVowel(word string) bool {
	r, _ := utf8.DecodeLastRuneInString(toLatin.Replace(word))
	return strings.ContainsRune("AEIOUaeiou", r)
}

func applyRules(name string) string {
	n := utf8.RuneCountInString(name)
	for _, r := range rules {
		if stem, ok := strings.CutSuffix(name, r.suffix); ok && n >= r.minLen {
			return stem + r.replacement
		}
	}
	return name + "E"
}

func capitalize(s string) string {
	s = strings.ToLower(s)
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
