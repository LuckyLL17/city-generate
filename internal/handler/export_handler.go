package handler

import (
	"net/http"
	"net/url"

	"city-generator/internal/model"
	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// ExportHandler 导出与分享接口
type ExportHandler struct {
	svc *service.CityService
	exp *service.ExportService
}

func NewExportHandler(svc *service.CityService, exp *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc, exp: exp}
}

// Markdown GET /api/v1/cities/:id/export/markdown
func (h *ExportHandler) Markdown(c *gin.Context) {
	city, found := h.fetch(c)
	if !found {
		return
	}
	md := h.exp.Markdown(city)
	c.Header("Content-Disposition", "attachment; filename="+filename(city.Name, ".md"))
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(md))
}

// JSON GET /api/v1/cities/:id/export/json
func (h *ExportHandler) JSON(c *gin.Context) {
	city, found := h.fetch(c)
	if !found {
		return
	}
	out, err := h.exp.JSON(city)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+filename(city.Name, ".json"))
	c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(out))
}

// PDF GET /api/v1/cities/:id/export/pdf
func (h *ExportHandler) PDF(c *gin.Context) {
	city, found := h.fetch(c)
	if !found {
		return
	}
	html := h.exp.PDFHTML(city)
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// Thumbnail GET /api/v1/cities/:id/export/thumbnail
func (h *ExportHandler) Thumbnail(c *gin.Context) {
	city, found := h.fetch(c)
	if !found {
		return
	}
	thumb := h.exp.Thumbnail(city)
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(thumb))
}

// Copy GET /api/v1/cities/:id/export/copy
func (h *ExportHandler) Copy(c *gin.Context) {
	city, found := h.fetch(c)
	if !found {
		return
	}
	ok(c, gin.H{"text": h.exp.CopyText(city)})
}

// fetch 取出当前用户的城市；失败时已写入响应
func (h *ExportHandler) fetch(c *gin.Context) (*model.City, bool) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return nil, false
	}
	city, err := h.svc.Get(c.GetUint("uid"), id)
	if err != nil {
		fail(c, err)
		return nil, false
	}
	return city, true
}

// filename 生成安全的下载文件名
func filename(name, ext string) string {
	if name == "" {
		return "city" + ext
	}
	return url.PathEscape(name) + ext
}
