package model

// Reconstruction separates the reference's scope from the project's interpretation.
type Reconstruction struct {
	ReferenceTitle string `json:"reference_title"`
	ReferenceURL   string `json:"reference_url"`
	ReferenceScope string `json:"reference_scope"`
	Interpretation string `json:"interpretation"`
}

var reconstructionNotes = map[string]map[string]Reconstruction{
	"苗族百褶裙": {
		"百褶工艺": {
			"苗族服饰", "https://www.ihchina.cn/Article/Index/detail?id=15049",
			"相关资料介绍苗族百褶裙及支系间的形制差异。",
			"模型可用于观察褶皱的分布。褶数和间距属于复原表现，迁徙寓意是馆藏讲解采用的叙事。",
		},
		"蜡染底纹": {
			"苗族服饰", "https://www.ihchina.cn/Article/Index/detail?id=15049",
			"相关资料介绍苗族服饰的蜡染工艺及几何纹。",
			"模型的蓝白配色和几何纹位置用于示意。星空与大地的寓意来自馆藏解读，缺少该具体纹样的独立出处。",
		},
		"裙摆刺绣": {
			"苗族服饰", "https://www.ihchina.cn/Article/Index/detail?id=15049",
			"相关资料介绍苗族服饰的刺绣工艺与纹样的地域差异。",
			"模型以裙缘花卉纹示意装饰部位。花纹排列和针脚细节属于艺术化表现。",
		},
	},
	"彝族蜡染百褶裙": {
		"蜡染火焰纹": {
			"彝族服饰", "https://www.ihchina.cn/ccr_detail/15327/",
			"相关资料介绍彝族服饰中可见火纹，具体式样因地区而异。",
			"模型用蓝白纹样示意裙身装饰。火焰纹的形状和分布属于复原表现，火崇拜的含义来自馆藏解读。",
		},
		"贴布绣饰": {
			"彝族服饰", "https://www.ihchina.cn/ccr_detail/15327/",
			"相关资料介绍彝族服饰的贴花及裙摆装饰。",
			"模型用彩色几何块示意布片贴饰。布片的具体色序、边缘和缝线属于艺术化表现。",
		},
		"百褶裙摆": {
			"彝族服饰", "https://www.ihchina.cn/ccr_detail/15327/",
			"相关资料介绍凉山地区百褶裙宽大的裙摆与细密的褶皱。",
			"模型展示裙摆展开的轮廓。褶距、展开角度和静态姿势属于复原表现。",
		},
	},
}

func attachReconstruction(annotation *Annotation) {
	if note, ok := reconstructionNotes[annotation.GarmentName][annotation.Title]; ok {
		annotation.Reconstruction = &note
	}
	annotation.GarmentName = ""
}
