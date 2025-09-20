package handler

import (
	"encoding/json"
	"forum1/utils"
	"net/http"
	"strings"

	_ "forum1/docs" // Swagger docs
)

type TemplateHandler struct{}

func NewTemplateHandler() *TemplateHandler {
	return &TemplateHandler{}
}

// GetTemplate возвращает JSON шаблон по имени
// @Summary Получить JSON шаблон
// @Description Возвращает JSON структуру конкретного шаблона
// @Tags JSON Templates
// @Accept json
// @Produce json
// @Param name path string true "Имя шаблона"
// @Success 200 {object} map[string]interface{} "JSON структура шаблона"
// @Failure 400 {string} string "Неверное имя шаблона"
// @Failure 404 {string} string "Шаблон не найден"
// @Router /api/templates/{name} [get]
func (h *TemplateHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/api/templates/"):]
	if name == "" {
		http.Error(w, "Template name required", http.StatusBadRequest)
		return
	}

	// Remove .json extension if present
	name = strings.TrimSuffix(name, ".json")

	template, err := utils.LoadJSONTemplate(name)
	if err != nil {
		http.Error(w, "Template not found: "+err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(template)
}

// ListTemplates возвращает список всех доступных JSON шаблонов
// @Summary Список JSON шаблонов
// @Description Возвращает список всех доступных JSON шаблонов
// @Tags JSON Templates
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Список шаблонов"
// @Router /api/templates [get]
func (h *TemplateHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	// This would scan the templates directory for .json files
	// For now, return a hardcoded list
	templates := []string{
		"layout",
		"home_page",
		"login_page",
		"register_page",
		"post_page",
		"board_page",
		"boards_list_page",
		"boards_search_page",
		"club_detail",
		"club_form",
		"clubs",
		"create_post_page",
		"messages_page",
		"notifications_page",
		"profile_page",
		"search_page",
		"settings_page",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"templates": templates,
		"count":     len(templates),
	})
}

// RenderTemplate рендерит JSON шаблон с переданными данными
// @Summary Рендерить JSON шаблон
// @Description Рендерит JSON шаблон с переданными данными
// @Tags JSON Templates
// @Accept json
// @Produce json
// @Param name path string true "Имя шаблона"
// @Param data body object true "Данные для рендеринга"
// @Success 200 {object} map[string]interface{} "Отрендеренный JSON"
// @Failure 400 {string} string "Неверные данные"
// @Failure 404 {string} string "Шаблон не найден"
// @Router /api/templates/{name}/render [post]
func (h *TemplateHandler) RenderTemplate(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/api/templates/"):]
	name = strings.TrimSuffix(name, "/render")
	name = strings.TrimSuffix(name, ".json")

	if name == "" {
		http.Error(w, "Template name required", http.StatusBadRequest)
		return
	}

	// Parse request body for template data
	var templateData interface{}
	if err := json.NewDecoder(r.Body).Decode(&templateData); err != nil {
		http.Error(w, "Invalid JSON data: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Render template with data
	result, err := utils.RenderJSONTemplate(name, templateData)
	if err != nil {
		http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetTemplateHTML возвращает HTML версию JSON шаблона
// @Summary HTML версия шаблона
// @Description Возвращает HTML версию JSON шаблона
// @Tags JSON Templates
// @Accept html
// @Produce html
// @Param name path string true "Имя шаблона"
// @Success 200 {string} string "HTML версия шаблона"
// @Failure 404 {string} string "Шаблон не найден"
// @Router /api/templates/{name}/html [get]
func (h *TemplateHandler) GetTemplateHTML(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/api/templates/"):]
	name = strings.TrimSuffix(name, "/html")
	name = strings.TrimSuffix(name, ".json")

	if name == "" {
		http.Error(w, "Template name required", http.StatusBadRequest)
		return
	}

	// Parse query parameters for template data
	queryData := make(map[string]interface{})
	for key, values := range r.URL.Query() {
		if len(values) > 0 {
			queryData[key] = values[0]
		}
	}

	// Render template with query data
	result, err := utils.RenderJSONTemplate(name, queryData)
	if err != nil {
		http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert JSON to HTML
	html, err := utils.JsonTemplateLoader.ConvertJSONToHTML(result)
	if err != nil {
		http.Error(w, "HTML conversion failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// PreviewTemplate возвращает предварительный просмотр JSON шаблона
// @Summary Предварительный просмотр шаблона
// @Description Возвращает предварительный просмотр JSON шаблона в HTML
// @Tags JSON Templates
// @Accept html
// @Produce html
// @Param name path string true "Имя шаблона"
// @Success 200 {string} string "Предварительный просмотр"
// @Failure 404 {string} string "Шаблон не найден"
// @Router /api/templates/{name}/preview [get]
func (h *TemplateHandler) PreviewTemplate(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/api/templates/"):]
	name = strings.TrimSuffix(name, "/preview")
	name = strings.TrimSuffix(name, ".json")

	if name == "" {
		http.Error(w, "Template name required", http.StatusBadRequest)
		return
	}

	// Load template without data for preview
	template, err := utils.LoadJSONTemplate(name)
	if err != nil {
		http.Error(w, "Template not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Convert to HTML for preview
	html, err := utils.JsonTemplateLoader.ConvertJSONToHTML(map[string]interface{}{
		"template_definitions": template.TemplateDefinitions,
		"html":                 template.HTML,
		"doctype":              template.Doctype,
	})
	if err != nil {
		http.Error(w, "HTML conversion failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}
