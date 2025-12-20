# Task: Keyboard Mapping RU↔EN

**ID:** GO-005
**Phase:** 1 - MVP
**Priority:** Critical
**Estimated Complexity:** Low
**Status:** COMPLETED

## Description

Create keyboard layout mapping between Russian and English keyboards.

## Acceptance Criteria

- [x] Create `layouts/ru_en.yaml` with full mapping (embedded in Go code instead)
- [x] Or embed map directly in Go code
- [x] Both directions: RU→EN and EN→RU
- [x] Include lowercase and uppercase

## Keyboard Mapping

```
Russian → English (QWERTY):
й→q ц→w у→e к→r е→t н→y г→u ш→i щ→o з→p х→[ ъ→]
ф→a ы→s в→d а→f п→g р→h о→j л→k д→l ж→; э→'
я→z ч→x с→c м→v и→b т→n ь→m б→, ю→.
```

## Implementation

```go
// switcher/mapping.go
package switcher

var ruToEn = map[rune]rune{
    // lowercase
    'й': 'q', 'ц': 'w', 'у': 'e', 'к': 'r', 'е': 't',
    'н': 'y', 'г': 'u', 'ш': 'i', 'щ': 'o', 'з': 'p',
    'х': '[', 'ъ': ']', 'ф': 'a', 'ы': 's', 'в': 'd',
    'а': 'f', 'п': 'g', 'р': 'h', 'о': 'j', 'л': 'k',
    'д': 'l', 'ж': ';', 'э': '\'', 'я': 'z', 'ч': 'x',
    'с': 'c', 'м': 'v', 'и': 'b', 'т': 'n', 'ь': 'm',
    'б': ',', 'ю': '.', 'ё': '`',
    // uppercase
    'Й': 'Q', 'Ц': 'W', 'У': 'E', 'К': 'R', 'Е': 'T',
    'Н': 'Y', 'Г': 'U', 'Ш': 'I', 'Щ': 'O', 'З': 'P',
    'Х': '{', 'Ъ': '}', 'Ф': 'A', 'Ы': 'S', 'В': 'D',
    'А': 'F', 'П': 'G', 'Р': 'H', 'О': 'J', 'Л': 'K',
    'Д': 'L', 'Ж': ':', 'Э': '"', 'Я': 'Z', 'Ч': 'X',
    'С': 'C', 'М': 'V', 'И': 'B', 'Т': 'N', 'Ь': 'M',
    'Б': '<', 'Ю': '>', 'Ё': '~',
}

var enToRu = make(map[rune]rune)

func init() {
    for ru, en := range ruToEn {
        enToRu[en] = ru
    }
}
```

## Files to Create

- `desktop/switcher/mapping.go`

## Dependencies

- GO-001 (Project Setup) - COMPLETED

## Completion Summary

Successfully implemented keyboard layout mapping between Russian and English with:
- `ruToEn` map: 66 character mappings (33 lowercase + 33 uppercase)
- `enToRu` map: Auto-generated via `init()` by inverting `ruToEn`

## Files Created

- `/Users/johnndolan/Documents/projects/WTFKey/desktop/switcher/mapping.go`

## Verification

Build verification completed successfully:
```bash
cd desktop && go build
```

No compilation errors. Keyboard mapping is ready for use by the layout converter.

## Next Steps

- GO-006: Implement layout converter
