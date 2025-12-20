# Task: Dictionary Files

**ID:** GO-007
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Create dictionary files with common words for Russian and English.

## Acceptance Criteria

- [x] Create `assets/dictionaries/ru_common.txt` with 10,000 Russian words
- [x] Create `assets/dictionaries/en_common.txt` with 10,000 English words
- [x] One word per line, lowercase
- [x] UTF-8 encoding

## Implementation

Download or compile word lists from:
- Russian: OpenCorpora, frequency lists
- English: Google 10000 words, NLTK corpora

### Minimal starter (for development):

**ru_common.txt** (top 100 words):
```
и
в
не
на
я
что
он
с
как
это
привет
мир
дом
день
год
...
```

**en_common.txt** (top 100 words):
```
the
be
to
of
and
a
in
that
have
hello
world
home
day
year
...
```

## Source URLs

- Russian: https://github.com/hingston/russian
- English: https://github.com/first20hours/google-10000-english

## Files to Create

- `desktop/assets/dictionaries/ru_common.txt`
- `desktop/assets/dictionaries/en_common.txt`

## Dependencies

- GO-001 (Project Setup) - COMPLETED

## Notes

Start with 1000 words for MVP, expand to 10,000 later. Quality over quantity - focus on most common words that users actually type.

## Completion Summary

Successfully downloaded full 10,000-word dictionaries from GitHub:
- Russian: https://github.com/hingston/russian (10000-russian-words-cyrillic-only.txt)
- English: https://github.com/first20hours/google-10000-english (google-10000-english.txt)

Both files are UTF-8 encoded, one word per line, lowercase.

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/dictionary/assets/dictionaries/ru_common.txt` (10,000 words)
- `/Users/johnndolan/Documents/projects/WTFKey/desktop/dictionary/assets/dictionaries/en_common.txt` (10,000 words)

## Next Steps

- GO-008: Implement dictionary loader
