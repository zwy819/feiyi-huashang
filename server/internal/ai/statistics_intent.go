package ai

import (
	"regexp"
	"strings"
)

var (
	groupedStatistics = regexp.MustCompile(`(?:按(?:照)?|各个?|每个?|哪个|哪些|哪几个)(省份|省|地区|地域|民族|工艺|技艺|朝代|年代)|(省份|省|地区|地域|民族|工艺|技艺|朝代|年代)(?:的?分布|分组|的?排名)`)
	countedCategory   = regexp.MustCompile(`(?:多少|几)(?:个|种|类)?\s*(省份|省|地区|地域|民族|工艺|技艺|朝代|年代)`)
	singleGarment     = regexp.MustCompile(`(?:这|那)(?:件|套|条|顶)|该(?:件|套)?服饰|它的`)
)

func statsDimension(q string) string {
	// “哪些装饰工艺”是特征枚举。询问“哪些工艺”或明确查询馆藏时才按分类汇总。
	listCategories := strings.Contains(q, "哪些") &&
		(groupedStatistics.MatchString(q) || containsAny(q, []string{"本馆", "馆藏", "展品", "藏品"}))
	if !listCategories && !containsAny(q, []string{"统计", "分布", "最多", "最常见", "数量", "排名", "多少", "几种", "几件", "几个", "哪几个", "哪个省", "哪个民族", "总数"}) {
		return ""
	}
	if singleGarment.MatchString(q) {
		return ""
	}
	if match := groupedStatistics.FindStringSubmatch(q); match != nil {
		return statisticsLabelDimension(match[1] + match[2])
	}
	if match := countedCategory.FindStringSubmatch(q); match != nil {
		return statisticsLabelDimension(match[1])
	}
	switch {
	case containsAny(q, []string{"多少件", "几件", "馆藏数量", "服饰数量", "藏品数量", "馆藏总数", "服饰总数", "藏品总数"}):
		return "garment"
	case containsAny(q, []string{"工艺", "技艺"}):
		return "craft"
	case containsAny(q, []string{"朝代", "年代"}):
		return "dynasty"
	case strings.Contains(q, "民族"):
		return "ethnic"
	case containsAny(q, []string{"省", "地区", "地域", "分布"}):
		return "province"
	case containsAny(q, []string{"馆藏", "服饰", "藏品"}) && statsMode(q) == "total":
		return "garment"
	default:
		return ""
	}
}

func statisticsLabelDimension(label string) string {
	switch label {
	case "省份", "省", "地区", "地域":
		return "province"
	case "民族":
		return "ethnic"
	case "工艺", "技艺":
		return "craft"
	case "朝代", "年代":
		return "dynasty"
	default:
		return ""
	}
}

func statsMode(q string) string {
	if groupedStatistics.MatchString(q) || containsAny(q, []string{"最多", "最常见", "排名", "分布", "哪些", "哪几个", "前几", "分别"}) {
		return "ranking"
	}
	if containsAny(q, []string{"多少", "数量", "总数", "总共", "一共", "几种", "几件", "几个"}) {
		return "total"
	}
	return "ranking"
}

func isDirectStatistics(q, dimension, mode string) bool {
	if dimension == "" || (dimension == "garment" && mode == "ranking") {
		return false
	}
	if containsAny(q, []string{"为什么", "为何", "原因", "解释", "分析", "说明了", "意味着", "比较", "对比", "差异", "区别", "推荐", "路线", "规划", "并", "以及", "同时"}) {
		return false
	}
	return groupedStatistics.MatchString(q) || countedCategory.MatchString(q) ||
		containsAny(q, []string{"统计", "多少", "几件", "几种", "数量", "总数", "最多", "最常见", "排名"})
}
