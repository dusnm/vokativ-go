// Copyright (C) 2026 Dušan Mitrović
// SPDX-License-Identifier: LGPL-3.0-only

package vokativ

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVokativ(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, want string
	}{
		// One name per rule, in rule order.
		{"Petar", "Petre"},
		{"Aleksandar", "Aleksandre"},
		{"Milica", "Milice"},
		{"Mica", "Mico"},
		{"Ceca", "Ceco"},
		{"Persa", "Perso"},
		{"Kolac", "Koče"},
		{"Znalac", "Znalče"},
		{"Mislilac", "Mislioče"},
		{"Žetelac", "Žeteoče"},
		{"Pisac", "Pišče"},
		{"Mudrac", "Mudrače"},
		{"Valjevac", "Valjevče"},
		{"Sužanj", "Sužnju"},
		{"Kavga", "Kavgo"},
		{"Feder", "Federu"},
		{"Darinka", "Darinka"},
		{"Marija", "Marija"},
		{"Pedja", "Pedja"},
		{"Sanja", "Sanja"},
		{"Maja", "Majo"},
		{"Sava", "Savo"},
		{"Dada", "Dado"},
		{"Sloba", "Slobo"},
		{"Raka", "Rako"},
		{"Dara", "Daro"},
		{"Pera", "Pero"},
		{"Bora", "Boro"},
		{"Vuk", "Vuče"},
		{"Predrag", "Predraže"},
		{"Petrović", "Petroviću"},
		{"Vanja", "Vanja"},
		{"Marko", "Marko"},
		{"Mile", "Mile"},
		{"Miki", "Miki"},
		{"Dušan", "Dušane"},

		// Exceptions.
		{"Miloš", "Miloše"},
		{"Uroš", "Uroše"},
		{"Урош", "Уроше"},
		{"Luka", "Luka"},
		{"Miodrag", "Miodrađe"},

		// Cyrillic in, Cyrillic out, including the digraphs Љ, Њ and Џ.
		{"Вук", "Вуче"},
		{"Милош", "Милоше"},
		{"Љубица", "Љубице"},
		{"Сужањ", "Сужњу"},
		{"Џеј", "Џеју"},

		// Input normalization.
		{"vUK", "Vuče"},
		{"  Vuk\n", "Vuče"},
		{" Вук ", "Вуче"},
		{"Вук Vuk", "Vuk vuče"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert := require.New(t)

			assert.Equal(tt.want, Vokativ(tt.name))
		})
	}
}

// TestDictionary checks every entry of the original vokativ-js dictionary,
// including those now covered by the rules rather than by exceptions.
func TestDictionary(t *testing.T) {
	t.Parallel()
	assert := require.New(t)

	f, err := os.Open("testdata/dictionary.txt")
	assert.NoError(err)
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		name, want, ok := strings.Cut(sc.Text(), " ")
		assert.Truef(ok, "malformed line: %q", sc.Text())

		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert := require.New(t)

			assert.Equal(capitalize(want), Vokativ(name))
		})
	}
	assert.NoError(sc.Err())
}

func TestFullName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		gender Gender
		want   string
	}{
		{"Dušan Mitrović", Masculine, "Dušane Mitroviću"},
		{"Dušica Mitrović", Feminine, "Dušice Mitrović"},
		{"Petar Kovač", Masculine, "Petre Kovaču"},
		{"Jelena Kovač", Feminine, "Jelena Kovač"},
		{"Ines Popov", Feminine, "Ines Popov"},
		{"Milica Bjelica", Feminine, "Milice Bjelice"},
		{"Mitrović", Masculine, "Mitroviću"},
		{"Mitrović", Feminine, "Mitrović"},
		{"Душан Митровић", Masculine, "Душане Митровићу"},
		{"Душица Митровић", Feminine, "Душице Митровић"},
		{"dušica mitrović", Feminine, "Dušice Mitrović"},
		{"  Dušan \t Mitrović ", Masculine, "Dušane Mitroviću"},
		{"", Feminine, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert := require.New(t)

			assert.Equal(tt.want, FullName(tt.name, tt.gender))
		})
	}
}
