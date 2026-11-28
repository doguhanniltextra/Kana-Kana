package japaneseutil

// jlptVocab maps common dictionary base forms to JLPT levels (5 = N5 ... 1 = N1).
var jlptVocab = map[string]int{
	"今日": 5, "学校": 5, "行く": 5, "食べる": 5, "飲む": 5,
	"見る": 5, "聞く": 5, "読む": 5, "書く": 5, "話す": 5,
	"日本": 5, "日本語": 5, "水": 5, "本": 5, "人": 5,
	"私": 5, "友達": 5, "時間": 5, "先生": 5, "学生": 5,
	"電車": 5, "駅": 5, "家": 5, "部屋": 5, "大きい": 5,
	"小さい": 5, "新しい": 5, "古い": 5, "良い": 5, "高い": 5,
	"買う": 5, "来る": 5, "する": 5, "ある": 5, "いる": 5,
	"勉強": 4, "約束": 4, "準備": 4, "経験": 4, "習慣": 4,
	"必要": 4, "特別": 4, "普通": 4, "説明": 4, "質問": 4,
	"届ける": 3, "続ける": 3, "決める": 3, "変える": 3, "調べる": 3,
	"状況": 2, "影響": 2, "解決": 2, "確認": 2, "比較": 2,
	"概念": 1, "把握": 1, "顕著": 1, "矛盾": 1, "洗練": 1,
}

// LookupJLPT returns the JLPT level (5..1) for a dictionary base form, or nil if unknown.
func LookupJLPT(baseForm string) *int {
	lvl, ok := jlptVocab[baseForm]
	if !ok {
		return nil
	}
	return &lvl
}
