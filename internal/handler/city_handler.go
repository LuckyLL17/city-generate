package handler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"city-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// CityHandler 城市接口：生成/查询/编辑/删除/重生成/集合/定制
type CityHandler struct {
	svc *service.CityService
}

func NewCityHandler(svc *service.CityService) *CityHandler {
	return &CityHandler{svc: svc}
}

func (h *CityHandler) uid(c *gin.Context) uint { return c.GetUint("uid") }

// Generate POST /api/v1/cities/generate
func (h *CityHandler) Generate(c *gin.Context) {
	var req struct {
		Name  string `json:"name" binding:"required"`
		Style string `json:"style" binding:"required"`
		Seed  int64  `json:"seed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("城市名与风格不可为空"))
		return
	}
	if !validStyle(req.Style) {
		fail(c, errors.New("风格仅支持：medieval/cyberpunk/steampunk/modern"))
		return
	}
	city, err := h.svc.Generate(h.uid(c), strings.TrimSpace(req.Name), req.Style, req.Seed)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// List GET /api/v1/cities
func (h *CityHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	list, total, err := h.svc.List(h.uid(c), page, size, c.Query("style"), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"list": list, "total": total, "page": page, "size": size})
}

// Get GET /api/v1/cities/:id
func (h *CityHandler) Get(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	city, err := h.svc.Get(h.uid(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// Update PUT /api/v1/cities/:id
func (h *CityHandler) Update(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, errors.New("请求体需为字段映射"))
		return
	}
	city, err := h.svc.Update(h.uid(c), id, body)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// Delete DELETE /api/v1/cities/:id
func (h *CityHandler) Delete(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.svc.Delete(h.uid(c), id); err != nil {
		fail(c, err)
		return
	}
	okMsg(c, "已删除", nil)
}

// Regenerate POST /api/v1/cities/:id/regenerate
func (h *CityHandler) Regenerate(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var req struct {
		Module string `json:"module" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("module 不可为空"))
		return
	}
	city, err := h.svc.RegenerateModule(h.uid(c), id, req.Module)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// Random GET /api/v1/cities/random
func (h *CityHandler) Random(c *gin.Context) {
	city, err := h.svc.Random(h.uid(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// Compare GET /api/v1/cities/compare?ids=1,2,3
func (h *CityHandler) Compare(c *gin.Context) {
	ids, err := parseIDs(c.Query("ids"))
	if err != nil {
		fail(c, err)
		return
	}
	list, err := h.svc.Compare(h.uid(c), ids)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, list)
}

// SetLock PUT /api/v1/cities/:id/lock
func (h *CityHandler) SetLock(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var req struct {
		Fields []string `json:"fields"`
	}
	_ = c.ShouldBindJSON(&req)
	city, err := h.svc.SetLockFields(h.uid(c), id, req.Fields)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// AddModule POST /api/v1/cities/:id/modules
func (h *CityHandler) AddModule(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var req struct {
		Name    string `json:"name" binding:"required"`
		Type    string `json:"type"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("模块名与内容不可为空"))
		return
	}
	d, err := h.svc.AddCustomModule(h.uid(c), id, req.Name, req.Type, req.Content)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, d)
}

// UpdateModule PUT /api/v1/cities/:id/modules/:mid
func (h *CityHandler) UpdateModule(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	mid, err := parseID(c.Param("mid"))
	if err != nil {
		fail(c, err)
		return
	}
	var req struct {
		Name    string `json:"name" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("模块名与内容不可为空"))
		return
	}
	if err := h.svc.UpdateCustomModule(h.uid(c), id, mid, req.Name, req.Content); err != nil {
		fail(c, err)
		return
	}
	okMsg(c, "已更新", nil)
}

// DeleteModule DELETE /api/v1/cities/:id/modules/:mid
func (h *CityHandler) DeleteModule(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	mid, err := parseID(c.Param("mid"))
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.svc.DeleteCustomModule(h.uid(c), id, mid); err != nil {
		fail(c, err)
		return
	}
	okMsg(c, "已删除", nil)
}

// AddNote POST /api/v1/cities/:id/notes
func (h *CityHandler) AddNote(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var req struct {
		Title string `json:"title" binding:"required"`
		Body  string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, errors.New("标题与正文不可为空"))
		return
	}
	city, err := h.svc.AddNote(h.uid(c), id, req.Title, req.Body)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

// SetTags PUT /api/v1/cities/:id/tags
func (h *CityHandler) SetTags(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var req struct {
		Tags []string `json:"tags"`
	}
	_ = c.ShouldBindJSON(&req)
	city, err := h.svc.SetTags(h.uid(c), id, req.Tags)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, city)
}

func validStyle(s string) bool {
	switch s {
	case "medieval", "cyberpunk", "steampunk", "modern":
		return true
	}
	return false
}

func parseID(s string) (uint, error) {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n == 0 {
		return 0, errors.New("ID 无效")
	}
	return uint(n), nil
}

// compareMaxCities 对比接口允许的最大城市数量
const compareMaxCities = 5

func parseIDs(s string) ([]uint, error) {
	parts := strings.Split(s, ",")
	out := make([]uint, 0, len(parts))
	seen := make(map[uint]struct{}, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			return nil, errors.New("城市 ID 列表存在空值")
		}
		n, err := strconv.ParseUint(trimmed, 10, 64)
		if err != nil || n == 0 {
			return nil, errors.New("城市 ID 无效")
		}
		id := uint(n)
		if _, ok := seen[id]; ok {
			return nil, errors.New("城市 ID 不可重复")
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) < 2 {
		return nil, errors.New("对比需提供至少两个城市 ID")
	}
	if len(out) > compareMaxCities {
		return nil, fmt.Errorf("对比最多支持 %d 个城市", compareMaxCities)
	}
	return out, nil
}
