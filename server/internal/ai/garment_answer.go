package ai

import (
	"strings"

	"nonlegacy-garment-3d/server/internal/model"
)

func garmentFacts(question string, garment *model.Garment) string {
	if garment == nil {
		return ""
	}
	question = strings.Trim(question, " 　？?。")
	for _, prefix := range []string{"请问", "馆藏中的", "馆藏中"} {
		question = strings.TrimLeft(strings.TrimPrefix(question, prefix), "，, 　")
	}
	question = strings.TrimPrefix(question, "《")
	for _, subject := range []string{garment.Name, "这件服饰", "这件衣服", "这件", "那件", "这套服饰", "该服饰", "它"} {
		if subject != "" && strings.HasPrefix(question, subject) {
			question = strings.TrimLeft(strings.TrimPrefix(question, subject), "》，, 　")
			break
		}
	}
	var facts []string
	for _, part := range strings.FieldsFunc(question, func(r rune) bool {
		return strings.ContainsRune("、，,；;？?", r)
	}) {
		part = strings.TrimPrefix(strings.TrimSpace(part), "的")
		var label, value string
		switch part {
		case "属于哪个民族", "是哪个民族的", "哪个民族", "民族是什么":
			label, value = "民族", garment.Ethnic
		case "主要使用什么工艺", "使用什么工艺", "用了什么工艺", "是什么工艺", "工艺是什么", "什么工艺":
			label, value = "工艺", garment.Craft
		default:
			return ""
		}
		if strings.TrimSpace(value) == "" {
			return ""
		}
		facts = append(facts, label+"："+value)
	}
	if len(facts) == 0 {
		return ""
	}
	return garment.Name + "的馆藏档案记载，" + strings.Join(facts, "；") + "。"
}

func isCatalogListRequest(question string, filters FilterSet) bool {
	if filters.Empty() {
		return false
	}
	question = strings.Trim(question, " 　？?。")
	question = strings.TrimLeft(strings.TrimPrefix(question, "请问"), "，, 　")
	for _, filter := range []string{filters.Province, filters.Ethnic, filters.Craft, filters.Dynasty} {
		if filter != "" {
			question = strings.Replace(question, filter, "", 1)
		}
	}
	for _, prefix := range []string{"省", "的"} {
		question = strings.TrimPrefix(question, prefix)
	}
	switch question {
	case "有哪些馆藏", "馆藏有哪些", "服饰有哪些", "有哪些服饰", "有哪些藏品", "馆藏服饰有哪些":
		return true
	default:
		return false
	}
}
