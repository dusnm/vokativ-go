# vokativ-go

[![Go Reference](https://pkg.go.dev/badge/github.com/dusnm/vokativ-go.svg)](https://pkg.go.dev/github.com/dusnm/vokativ-go)
[![License](https://img.shields.io/github/license/dusnm/vokativ-go)](COPYING.LESSER)
[![Release](https://img.shields.io/github/v/release/dusnm/vokativ-go)](https://github.com/dusnm/vokativ-go/releases/latest)

Declines Serbian personal names into the vocative case. Should also work for
Croatian, Bosnian and Montenegrin names.

Go port of [vokativ-js](https://www.npmjs.com/package/vokativ-js) by Vuk Stanković,
itself a port of the PHP library [Vokativ](https://github.com/avramovic/Vokativ)
by Nemanja Avramović.

```go
import "github.com/dusnm/vokativ-go"

vokativ.Vokativ("Dušan")    // "Dušane"
vokativ.Vokativ("Petar")    // "Petre"
vokativ.Vokativ("Vuk")      // "Vuče"
vokativ.Vokativ("Milica")   // "Milice"
vokativ.Vokativ("Petrović") // "Petroviću"
vokativ.Vokativ("Miloš")    // "Miloše"

vokativ.Vokativ("Вук")    // "Вуче"
vokativ.Vokativ("Љубица") // "Љубице"
```

`FullName` declines every word of a full name. Women's surnames ending in a
consonant don't decline, so it needs the gender:

```go
vokativ.FullName("Dušan Mitrović", vokativ.Masculine)  // "Dušane Mitroviću"
vokativ.FullName("Dušica Mitrović", vokativ.Feminine)  // "Dušice Mitrović"
vokativ.FullName("Душица Митровић", vokativ.Feminine)  // "Душице Митровић"
```

A name written entirely in Cyrillic is returned in Cyrillic, anything else in
Latin. The result is always capitalized. Names are declined by suffix rules,
with a small dictionary of exceptions.

## Differences from vokativ-js

### Fixes

- ~~**Cyrillic digraphs.** vokativ-js split Љ, Њ and Џ into two letters when
  returning Cyrillic (`Љубица` → `Лјубице`, `Немања` → `Неманја`). They now come
  back intact: `Љубице`, `Немања`.~~ Fixed upstream in
  [vuk/vokativ-js#14](https://github.com/vuk/vokativ-js/pull/14), released in
  vokativ-js 3.4.2.
- **Surrounding whitespace.** Input is trimmed before its script is detected, so
  `" Вук "` returns `Вуче` instead of switching to Latin `Vuče`.
- **Empty input** returns `""` instead of `"Е"`.
- **Uroš** is declined as the more common `Uroše` rather than `Urošu`.

### Improvements

- **`FullName` with gender.** Declines every word of a full name. With
  `Feminine`, words ending in a consonant are left unchanged, because women's
  surnames such as Mitrović or Kovač don't decline (`Dušice Mitrović`, not
  `Dušice Mitroviću`). vokativ-js has no notion of gender.
- **Simpler API.** A single stateless function replaces the `Vocative` class with
  its duplicated async `make` and sync `call` methods and its `getSource` and
  `getCyrillic` getters.
- **Smaller dictionary.** 130 of the 206 exceptions only repeated what the rules
  already produce and were removed. The remaining 76 are true exceptions; the
  tests still check all 206 original entries.
- **No dependencies.** lodash and striptags are gone. Note that HTML tags are no
  longer stripped from input; sanitize it before calling if needed.

## License

Copyright (C) 2026 Dušan Mitrović

This library is free software: you can redistribute it and/or modify it under
the terms of the GNU Lesser General Public License, version 3 only, as published
by the Free Software Foundation. See [COPYING.LESSER](COPYING.LESSER) and
[COPYING](COPYING).

The suffix rules and the exceptions dictionary are derived from
[vokativ-js](https://github.com/vuk/vokativ-js) and
[Vokativ](https://github.com/avramovic/Vokativ), both under the MIT license;
see [NOTICE](NOTICE).
