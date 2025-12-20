package switcher

// ruToEn maps Russian keyboard characters to their English QWERTY equivalents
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

// enToRu maps English QWERTY characters to their Russian keyboard equivalents
var enToRu = make(map[rune]rune)

func init() {
	for ru, en := range ruToEn {
		enToRu[en] = ru
	}
}
