package japaneseutil

import "fmt"

// AddFurigana formats surface and reading as "surface[reading]" when they differ.
func AddFurigana(surface, reading string) string {
	if reading == "" || reading == surface || KatakanaToHiragana(surface) == reading {
		return surface
	}
	return fmt.Sprintf("%s[%s]", surface, reading)
}
