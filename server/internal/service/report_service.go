package service

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strings"
	"time"

	"nonlegacy-garment-3d/server/internal/model"

	"github.com/jung-kurt/gofpdf"
)

//go:embed fonts/simhei.ttf
var simheiTTF []byte

//go:embed fonts/simkai.ttf
var simkaiTTF []byte

// 嵌入字体族：楷体做标题（书卷气），黑体做正文（可读性）。
// gofpdf 内置 Helvetica 仅覆盖拉丁字符，中文会渲染为乱码。
const (
	fontKai = "kai"
	fontHei = "hei"
)

// 莫高窟配色，与 client/tailwind.config.js 的 mogao 色板保持一致
type pdfColor struct{ R, G, B int }

var (
	colorCinnabar  = pdfColor{196, 58, 49}   // 朱砂红 mogao-cinnabar
	colorGold      = pdfColor{184, 134, 45}  // 描金 mogao-gold
	colorOchre     = pdfColor{200, 155, 94}  // 土黄 mogao-ochre
	colorOchreDeep = pdfColor{143, 102, 57}  // 土黄-700
	colorLapis     = pdfColor{46, 74, 122}   // 青金石蓝 mogao-lapis
	colorPaper     = pdfColor{252, 250, 247} // 铅白纸色 leadwhite-100
	colorCream     = pdfColor{245, 232, 216} // 信息条底色 ochre-100
	colorInk       = pdfColor{61, 48, 42}    // 墨色正文
	colorMuted     = pdfColor{138, 126, 110} // 弱化文字
)

// ImagePayload 保存报告内嵌图片及其图注与尺寸。
type ImagePayload struct {
	data          []byte
	tp, caption   string
	width, height int
}

type ReportService struct {
	garmentStore *model.GarmentStore
}

func NewReportService(garmentStore *model.GarmentStore) *ReportService {
	return &ReportService{garmentStore: garmentStore}
}

// ParseImageDataURL 解析客户端提交的 dataURL（仅接受 JPEG/PNG），非法返回 nil
func ParseImageDataURL(dataURL, kind string) *ImagePayload {
	var tp string
	switch {
	case strings.HasPrefix(dataURL, "data:image/jpeg;base64,"):
		tp, dataURL = "JPG", strings.TrimPrefix(dataURL, "data:image/jpeg;base64,")
	case strings.HasPrefix(dataURL, "data:image/png;base64,"):
		tp, dataURL = "PNG", strings.TrimPrefix(dataURL, "data:image/png;base64,")
	default:
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(dataURL)
	if err != nil || len(data) == 0 {
		return nil
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > 4096 || config.Height > 4096 ||
		(tp == "JPG" && format != "jpeg") || (tp == "PNG" && format != "png") {
		return nil
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return nil
	}
	caption := "三维模型预览"
	switch kind {
	case "cover":
		caption = "馆藏封面"
	case "reconstruction":
		caption = "数字复原图"
	}
	return &ImagePayload{data: data, tp: tp, caption: caption, width: config.Width, height: config.Height}
}

// GeneratePDF 生成收藏报告。images 为服饰 ID → 预览图（可缺失，缺失时该页显示占位面板）。
func (s *ReportService) GeneratePDF(ids []int64, images map[int64]*ImagePayload) ([]byte, error) {
	var garments []*model.Garment
	for _, id := range ids {
		g, err := s.garmentStore.GetByID(id)
		if err != nil {
			continue
		}
		garments = append(garments, g)
	}

	if len(garments) == 0 {
		return nil, fmt.Errorf("未找到指定的服饰")
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(18, 28, 18)
	pdf.SetAutoPageBreak(true, 23)
	pdf.SetTitle("非遗华裳收藏图册", true)
	pdf.AddUTF8FontFromBytes(fontKai, "", simkaiTTF)
	pdf.AddUTF8FontFromBytes(fontKai, "B", simkaiTTF)
	pdf.AddUTF8FontFromBytes(fontHei, "", simheiTTF)
	pdf.AddUTF8FontFromBytes(fontHei, "B", simheiTTF)

	pdf.SetHeaderFunc(func() {
		setFill(pdf, colorPaper)
		pdf.Rect(0, 0, 210, 297, "F")
		if pdf.PageNo() > 1 {
			pdfLabel(pdf, 18, 12, 174, fontHei, 9, colorLapis, "非遗华裳  /  馆藏档案")
			reportRule(pdf, 21)
		}
		pdf.SetXY(18, 28)
	})
	pdf.SetFooterFunc(func() {
		if pdf.PageNo() == 1 {
			return
		}
		reportRule(pdf, 280)
		pdfLabel(pdf, 18, 283, 150, fontHei, 8, colorMuted, "非遗华裳  /  收藏图册")
		pdfLabel(pdf, 178, 283, 14, fontHei, 8, colorInk, fmt.Sprintf("%02d", pdf.PageNo()))
	})
	writeCover(pdf, garments, images)

	for _, g := range garments {
		writeGarmentPage(pdf, g, images[g.ID])
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func setFill(pdf *gofpdf.Fpdf, c pdfColor) { pdf.SetFillColor(c.R, c.G, c.B) }
func setText(pdf *gofpdf.Fpdf, c pdfColor) { pdf.SetTextColor(c.R, c.G, c.B) }
func setDraw(pdf *gofpdf.Fpdf, c pdfColor) { pdf.SetDrawColor(c.R, c.G, c.B) }

func pdfLabel(pdf *gofpdf.Fpdf, x, y, width float64, font string, size float64, color pdfColor, text string) {
	pdf.SetFont(font, "", size)
	setText(pdf, color)
	pdf.SetXY(x, y)
	pdf.CellFormat(width, 6, text, "", 0, "L", false, 0, "")
}

func reportRule(pdf *gofpdf.Fpdf, y float64) {
	setDraw(pdf, colorOchre)
	pdf.SetLineWidth(0.25)
	pdf.Line(18, y, 192, y)
}

func writeCover(pdf *gofpdf.Fpdf, garments []*model.Garment, images map[int64]*ImagePayload) {
	pdf.AddPage()
	setFill(pdf, colorLapis)
	pdf.Rect(0, 0, 210, 109, "F")
	setFill(pdf, colorGold)
	pdf.Rect(18, 20, 14, 0.8, "F")
	pdfLabel(pdf, 18, 27, 174, fontHei, 11, colorCream, "非遗华裳  /  数字博物馆")
	pdfLabel(pdf, 16, 50, 178, fontKai, 36, colorPaper, "非遗服饰收藏图册")
	pdfLabel(pdf, 18, 79, 174, fontHei, 11, colorCream,
		fmt.Sprintf("共收录 %d 件馆藏    %s", len(garments), time.Now().Format("2006 年 01 月 02 日")))

	var gallery []*model.Garment
	for _, garment := range garments {
		if images[garment.ID] != nil {
			gallery = append(gallery, garment)
			if len(gallery) == 3 {
				break
			}
		}
	}
	if len(gallery) > 0 {
		width := (174 - 4*float64(len(gallery)-1)) / float64(len(gallery))
		for i, garment := range gallery {
			x := 18 + float64(i)*(width+4)
			drawReportImage(pdf, garment.ID, images[garment.ID], x, 119, width, 97)
			pdf.SetFont(fontHei, "", 9)
			pdfLabel(pdf, x, 218, width, fontHei, 9, colorInk, fitReportLine(pdf, garment.Name, width-2))
		}
	} else {
		pdfLabel(pdf, 18, 125, 174, fontKai, 18, colorLapis, "本册馆藏")
		for i, garment := range garments {
			if i == 7 {
				break
			}
			pdf.SetFont(fontHei, "", 12)
			pdfLabel(pdf, 18, 144+float64(i)*12, 174, fontHei, 12, colorInk, fitReportLine(pdf, garment.Name, 170))
		}
	}
	reportRule(pdf, 263)
	pdfLabel(pdf, 18, 268, 174, fontHei, 9, colorMuted, "非遗华裳 3D 数字博物馆")
}

func drawReportImage(pdf *gofpdf.Fpdf, id int64, img *ImagePayload, x, y, w, h float64) {
	setFill(pdf, colorCream)
	pdf.Rect(x, y, w, h, "F")
	if img == nil {
		pdf.SetFont(fontHei, "", 11)
		setText(pdf, colorMuted)
		pdf.SetXY(x, y+h/2-3)
		pdf.CellFormat(w, 6, "暂无馆藏图", "", 0, "C", false, 0, "")
		return
	}
	key := fmt.Sprintf("garment-%d", id)
	pdf.RegisterImageOptionsReader(key, gofpdf.ImageOptions{ImageType: img.tp}, bytes.NewReader(img.data))
	scale := math.Min((w-4)/float64(img.width), (h-4)/float64(img.height))
	width, height := float64(img.width)*scale, float64(img.height)*scale
	pdf.ImageOptions(key, x+(w-width)/2, y+(h-height)/2, width, height, false, gofpdf.ImageOptions{}, 0, "")
}

func fitReportLine(pdf *gofpdf.Fpdf, text string, width float64) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if pdf.GetStringWidth(text) <= width {
		return text
	}
	for len(runes) > 0 && pdf.GetStringWidth(string(runes)+"…") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func writeGarmentPage(pdf *gofpdf.Fpdf, g *model.Garment, img *ImagePayload) {
	pdf.AddPage()
	pdf.SetFont(fontKai, "", 25)
	pdfLabel(pdf, 18, 28, 174, fontKai, 25, colorLapis, fitReportLine(pdf, g.Name, 171))
	dynasty := g.Dynasty
	if dynasty != "" && !strings.HasSuffix(dynasty, "代") {
		dynasty += "代"
	}
	var subtitle []string
	for _, field := range []string{dynasty, g.Ethnic, g.Province} {
		if field != "" {
			subtitle = append(subtitle, field)
		}
	}
	pdf.SetFont(fontHei, "", 10)
	pdfLabel(pdf, 18, 43, 174, fontHei, 10, colorMuted, fitReportLine(pdf, strings.Join(subtitle, "  /  "), 171))

	drawReportImage(pdf, g.ID, img, 18, 58, 112, 115)
	if img != nil {
		pdfLabel(pdf, 18, 175, 112, fontHei, 9, colorOchreDeep, img.caption)
	}

	y := 58.0
	for _, field := range [][2]string{{"朝代", dynasty}, {"民族", g.Ethnic}, {"省份", g.Province}, {"工艺", g.Craft}, {"材质", g.Material}, {"纹样", g.Pattern}} {
		if field[1] == "" {
			continue
		}
		setDraw(pdf, colorOchre)
		pdf.SetLineWidth(0.18)
		pdf.Line(138, y, 192, y)
		pdfLabel(pdf, 138, y+1, 54, fontHei, 8, colorOchreDeep, field[0])
		pdf.SetFont(fontHei, "", 10)
		pdfLabel(pdf, 138, y+7, 54, fontHei, 10, colorInk, fitReportLine(pdf, field[1], 51))
		y += 18
	}
	pdf.SetXY(18, 191)
	if pdfName := strings.Join(strings.Fields(g.Name), " "); pdfName != "" {
		pdf.SetFont(fontKai, "", 25)
		if pdf.GetStringWidth(pdfName) > 171 {
			writeSection(pdf, "馆藏名称", g.Name)
		}
	}
	for _, field := range [][2]string{{"工艺", g.Craft}, {"材质", g.Material}, {"纹样", g.Pattern}} {
		pdf.SetFont(fontHei, "", 10)
		if pdf.GetStringWidth(strings.Join(strings.Fields(field[1]), " ")) > 51 {
			writeSection(pdf, field[0], field[1])
		}
	}
	writeSection(pdf, "文化寓意", g.CulturalMeaning)
	writeSection(pdf, "馆藏说明", g.Description)
}

func writeSection(pdf *gofpdf.Fpdf, title, body string) {
	if strings.TrimSpace(body) == "" {
		return
	}
	if pdf.GetY() > 254 {
		pdf.AddPage()
	}
	y := pdf.GetY()
	setFill(pdf, colorCinnabar)
	pdf.Rect(18, y+1.8, 1.2, 4, "F")
	pdfLabel(pdf, 21, y, 171, fontHei, 12, colorLapis, title)
	pdf.SetFont(fontHei, "", 10.5)
	setText(pdf, colorInk)
	pdf.SetXY(18, y+8)
	pdf.MultiCell(174, 5.8, body, "", "L", false)
	pdf.Ln(4)
}

// parseIDs parses comma-separated ID string
func ParseIDs(s string) []int64 {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var ids []int64
	for _, p := range parts {
		var id int64
		if _, err := fmt.Sscanf(strings.TrimSpace(p), "%d", &id); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}
