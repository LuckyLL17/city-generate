package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"city-generator/internal/model"
)

// ExportService 导出与分享：Markdown / JSON / PDF(打印HTML) / 文本缩略图 / 复制文本
type ExportService struct{}

func NewExportService() *ExportService { return &ExportService{} }

// Markdown 导出为 Markdown 文档
func (e *ExportService) Markdown(c *model.City) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", c.Name)
	if aliases := decodeStrings(c.Aliases); len(aliases) > 0 {
		fmt.Fprintf(&b, "> 别名：%s\n\n", strings.Join(aliases, "、"))
	}
	fmt.Fprintf(&b, "> 格言：\"%s\"\n\n", c.Motto)
	b.WriteString("## 城市概况\n\n")
	fmt.Fprintf(&b, "- 建立年份：%s\n- 人口规模：%s\n- 城市面积：%s\n\n", c.FoundedYear, c.Population, c.Area)
	b.WriteString("## 历史脉络\n\n")
	for _, ev := range decodeHistory(c.History) {
		fmt.Fprintf(&b, "- **%s**（%s）：%s\n  → %s\n", ev.Title, ev.Year, ev.Description, ev.Consequence)
	}
	b.WriteString("\n## 地理环境\n\n")
	fmt.Fprintf(&b, "- 地形：%s\n- 气候：%s\n- 河流：%s\n- 自然资源：%s\n\n",
		c.Terrain, c.Climate, c.Rivers, strings.Join(decodeStrings(c.Resources), "、"))
	b.WriteString("## 行政区划\n\n")
	for _, d := range decodeDistricts(c.Districts) {
		fmt.Fprintf(&b, "- **%s**：%s\n", d.Name, d.Function)
	}
	b.WriteString("\n## 著名地标\n\n")
	for _, l := range decodeLandmarks(c.Landmarks) {
		tag := ""
		if l.CityWide {
			tag = "【全城】"
		}
		fmt.Fprintf(&b, "- %s%s：%s\n", tag, l.Name, l.Description)
	}
	b.WriteString("\n## 居民特征\n\n")
	if r := decodeResidents(c.Residents); r != nil {
		fmt.Fprintf(&b, "- 主要民族：%s\n- 通用语言：%s\n- 宗教信仰：%s\n- 性格倾向：%s\n",
			strings.Join(r.Ethnicity, "、"), r.Language, r.Religion, strings.Join(r.Personality, "、"))
	}
	b.WriteString("\n## 经济产业\n\n")
	if ec := decodeEconomy(c.Economy); ec != nil {
		fmt.Fprintf(&b, "- 支柱产业：%s\n- 特色产品：%s\n- 贸易伙伴：%s\n",
			strings.Join(ec.PillarIndustries, "、"), strings.Join(ec.SpecialtyProducts, "、"), strings.Join(ec.TradePartners, "、"))
	}
	b.WriteString("\n## 交通网络\n\n")
	if t := decodeTransport(c.Transport); t != nil {
		fmt.Fprintf(&b, "- 对外交通：%s\n- 城内交通：%s\n", strings.Join(t.External, "、"), strings.Join(t.Internal, "、"))
	}
	b.WriteString("\n## 社会阶层\n\n")
	for _, sc := range decodeSocialClasses(c.SocialClasses) {
		fmt.Fprintf(&b, "- **%s**（%s，%s）\n", sc.Name, sc.Proportion, sc.Status)
	}
	b.WriteString("\n## 当前冲突与张力\n\n")
	for _, cf := range decodeConflicts(c.CurrentConflicts) {
		fmt.Fprintf(&b, "- **%s·%s**：%s（%s）\n", cf.Category, cf.Title, cf.Desc, cf.Intensity)
	}
	b.WriteString("\n## 城市氛围\n\n")
	if a := decodeAtmosphere(c.Atmosphere); a != nil {
		fmt.Fprintf(&b, "- 主色调：%s\n- 气味：%s\n- 声音：%s\n", a.Color, a.Smell, a.Sound)
	}
	if details := c.Details; len(details) > 0 {
		b.WriteString("\n## 自定义模块\n\n")
		for _, d := range details {
			fmt.Fprintf(&b, "### %s\n\n%s\n\n", d.ModuleName, d.Content)
		}
	}
	if notes := decodeNotes(c.CustomNotes); len(notes) > 0 {
		b.WriteString("\n## 灵感备注\n\n")
		for _, n := range notes {
			fmt.Fprintf(&b, "- **%s**：%s\n", n.Title, n.Body)
		}
	}
	return b.String()
}

// JSON 导出为格式化 JSON
func (e *ExportService) JSON(c *model.City) (string, error) {
	out := struct {
		*model.City
		PlainTags []string `json:"plain_tags"`
	}{City: c}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// PDFHTML 生成可打印为 PDF 的 HTML 页面
func (e *ExportService) PDFHTML(c *model.City) string {
	md := e.Markdown(c)
	body := mdToSimpleHTML(md)
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8">
<title>%s 城市设定</title>
<style>
@page { size: A4; margin: 18mm; }
body { font-family: "PingFang SC", "Microsoft YaHei", serif; line-height: 1.7; color: #1a1a1a; max-width: 760px; margin: 0 auto; }
h1 { border-bottom: 3px solid #444; padding-bottom: 8px; }
h2 { border-left: 5px solid #888; padding-left: 10px; margin-top: 24px; }
blockquote { color: #555; border-left: 3px solid #ccc; margin: 8px 0; padding-left: 12px; }
.print-hint { text-align:center; color:#999; margin-bottom:16px; }
@media print { .print-hint { display: none; } }
</style></head><body>
<div class="print-hint">使用浏览器的「打印」功能，选择「另存为 PDF」即可保存</div>
%s
<script>window.onload=function(){ setTimeout(function(){ window.print(); }, 300); }</script>
</body></html>`, c.Name, body)
}

// Thumbnail 文字版城市缩略图（ASCII 地图）
func (e *ExportService) Thumbnail(c *model.City) string {
	var b strings.Builder
	fmt.Fprintf(&b, "╔════════════════════════════════╗\n")
	title := center(c.Name, 30)
	fmt.Fprintf(&b, "║%s║\n", title)
	fmt.Fprintf(&b, "╠════════════════════════════════╣\n")
	fmt.Fprintf(&b, "║ 风格：%-24s║\n", c.Style)
	fmt.Fprintf(&b, "║ 人口：%-24s║\n", c.Population)
	fmt.Fprintf(&b, "║ 面积：%-24s║\n", c.Area)
	fmt.Fprintf(&b, "╠════════════════════════════════╣\n")
	districts := decodeDistricts(c.Districts)
	for i, d := range districts {
		line := fmt.Sprintf(" □ %s - %s", d.Name, d.Function)
		fmt.Fprintf(&b, "║%-30.30s║\n", trunc(line, 30))
		if i >= 5 {
			break
		}
	}
	fmt.Fprintf(&b, "╚════════════════════════════════╝\n")
	return b.String()
}

// CopyText 复制用纯文本
func (e *ExportService) CopyText(c *model.City) string {
	var b strings.Builder
	fmt.Fprintf(&b, "【%s】%s\n", c.Name, c.Style)
	fmt.Fprintf(&b, "格言：%s\n", c.Motto)
	fmt.Fprintf(&b, "%s / %s / %s\n", c.FoundedYear, c.Population, c.Area)
	if a := decodeAtmosphere(c.Atmosphere); a != nil {
		fmt.Fprintf(&b, "氛围：%s | %s | %s\n", a.Color, a.Smell, a.Sound)
	}
	return b.String()
}

// --- Markdown 转简 HTML（仅满足导出展示需要） ---
func mdToSimpleHTML(md string) string {
	lines := strings.Split(md, "\n")
	var b strings.Builder
	inList := false
	closeList := func() {
		if inList {
			b.WriteString("</ul>\n")
			inList = false
		}
	}
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(t, "# "):
			closeList()
			b.WriteString("<h1>" + t[2:] + "</h1>\n")
		case strings.HasPrefix(t, "## "):
			closeList()
			b.WriteString("<h2>" + t[3:] + "</h2>\n")
		case strings.HasPrefix(t, "### "):
			closeList()
			b.WriteString("<h3>" + t[4:] + "</h3>\n")
		case strings.HasPrefix(t, "> "):
			closeList()
			b.WriteString("<blockquote>" + t[2:] + "</blockquote>\n")
		case strings.HasPrefix(t, "- "):
			if !inList {
				b.WriteString("<ul>\n")
				inList = true
			}
			b.WriteString("<li>" + inlineMD(t[2:]) + "</li>\n")
		default:
			if t == "" {
				closeList()
			} else {
				closeList()
				b.WriteString("<p>" + inlineMD(t) + "</p>\n")
			}
		}
	}
	closeList()
	return b.String()
}

func inlineMD(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	return s
}

func center(s string, w int) string {
	r := []rune(s)
	pad := w - len(r)
	if pad < 0 {
		return string(r[:w])
	}
	left := pad / 2
	right := pad - left
	return strings.Repeat(" ", left) + string(r) + strings.Repeat(" ", right)
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s + strings.Repeat(" ", n-len(r))
}

func decodeHistory(s string) []model.HistoryEvent {
	var out []model.HistoryEvent
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
func decodeDistricts(s string) []model.District {
	var out []model.District
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
func decodeLandmarks(s string) []model.Landmark {
	var out []model.Landmark
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
func decodeResidents(s string) *model.Residents {
	if s == "" {
		return nil
	}
	var out model.Residents
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return &out
}
func decodeEconomy(s string) *model.Economy {
	if s == "" {
		return nil
	}
	var out model.Economy
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return &out
}
func decodeTransport(s string) *model.Transport {
	if s == "" {
		return nil
	}
	var out model.Transport
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return &out
}
func decodeSocialClasses(s string) []model.SocialClass {
	var out []model.SocialClass
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
func decodeConflicts(s string) []model.Conflict {
	var out []model.Conflict
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
func decodeAtmosphere(s string) *model.Atmosphere {
	if s == "" {
		return nil
	}
	var out model.Atmosphere
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return &out
}
