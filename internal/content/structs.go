package content

import "github.com/google/uuid"

// DictEntry represents a normalized JMdict dictionary record.
type DictEntry struct {
	ID          uuid.UUID `json:"id"`
	Surface     string    `json:"surface"`
	ReadingKana string    `json:"reading_kana"`
	ReadingRoma string    `json:"reading_roma"`
	POS         []string  `json:"pos"`
	Meanings    []string  `json:"meanings"`
	JLPTLevel   *int16    `json:"jlpt_level,omitempty"`
	IsCommon    bool      `json:"is_common"`
}

// KanjiEntry represents a normalized KANJIDIC2 character record.
type KanjiEntry struct {
	ID          uuid.UUID `json:"id"`
	Character   string    `json:"character"`
	Meanings    []string  `json:"meanings"`
	OnReadings  []string  `json:"on_readings"`
	KunReadings []string  `json:"kun_readings"`
	JLPTLevel   *int16    `json:"jlpt_level,omitempty"`
	StrokeCount *int16    `json:"stroke_count,omitempty"`
	Grade       *int16    `json:"grade,omitempty"`
}

type jmdictXMLEntry struct {
	Kele []struct {
		Keb string   `xml:"keb"`
		Pri []string `xml:"ke_pri"`
	} `xml:"k_ele"`
	Rele []struct {
		Reb string   `xml:"reb"`
		Pri []string `xml:"re_pri"`
	} `xml:"r_ele"`
	Sense []struct {
		POS   []string `xml:"pos"`
		Gloss []struct {
			Lang string `xml:"lang,attr"`
			Text string `xml:",chardata"`
		} `xml:"gloss"`
	} `xml:"sense"`
}

type kanjidicXMLCharacter struct {
	Literal string `xml:"literal"`
	Misc    struct {
		Grade       *int16 `xml:"grade"`
		StrokeCount *int16 `xml:"stroke_count"`
		JLPT        *int16 `xml:"jlpt"`
	} `xml:"misc"`
	ReadingMeaning struct {
		RMGroup []struct {
			Readings []struct {
				Type  string `xml:"r_type,attr"`
				Value string `xml:",chardata"`
			} `xml:"reading"`
			Meanings []struct {
				Lang  string `xml:"m_lang,attr"`
				Value string `xml:",chardata"`
			} `xml:"meaning"`
		} `xml:"rmgroup"`
	} `xml:"reading_meaning"`
}
