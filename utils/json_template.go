package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

// JSONTemplate represents a JSON template structure
type JSONTemplate struct {
	TemplateDefinitions map[string]interface{} `json:"template_definitions,omitempty"`
	Doctype             string                 `json:"doctype,omitempty"`
	HTML                map[string]interface{} `json:"html,omitempty"`
	Scripts             map[string]interface{} `json:"scripts,omitempty"`
}

// JSONTemplateLoader handles loading and managing JSON templates
type JSONTemplateLoader struct {
	templatesBase string
	templates     map[string]*JSONTemplate
}

// NewJSONTemplateLoader creates a new JSON template loader
func NewJSONTemplateLoader() *JSONTemplateLoader {
	return &JSONTemplateLoader{
		templates: make(map[string]*JSONTemplate),
	}
}

// LoadJSONTemplate loads a JSON template from file
func (jtl *JSONTemplateLoader) LoadJSONTemplate(name string) (*JSONTemplate, error) {
	// Check if already loaded
	if template, exists := jtl.templates[name]; exists {
		return template, nil
	}

	// Find templates directory
	base := ensureTemplatesBase()
	jsonFile := filepath.Join(base, name+".json")

	// Check if JSON file exists, fallback to HTML
	if _, err := os.Stat(jsonFile); os.IsNotExist(err) {
		// Try to load from HTML and convert
		htmlFile := filepath.Join(base, name+".html")
		if _, err := os.Stat(htmlFile); err == nil {
			return jtl.convertHTMLToJSON(htmlFile, name)
		}
		return nil, fmt.Errorf("template %s not found", name)
	}

	// Load JSON template
	data, err := ioutil.ReadFile(jsonFile)
	if err != nil {
		return nil, err
	}

	var jsonTemplate JSONTemplate
	if err := json.Unmarshal(data, &jsonTemplate); err != nil {
		return nil, err
	}

	// Cache the template
	jtl.templates[name] = &jsonTemplate
	return &jsonTemplate, nil
}

// convertHTMLToJSON converts HTML template to JSON (placeholder)
func (jtl *JSONTemplateLoader) convertHTMLToJSON(htmlFile, name string) (*JSONTemplate, error) {
	// This is a simplified conversion - in real implementation,
	// you'd parse HTML and convert to JSON structure
	return &JSONTemplate{
		TemplateDefinitions: map[string]interface{}{
			"title":   "Converted from HTML",
			"content": "This template was converted from HTML",
		},
	}, nil
}

// RenderJSONTemplate renders a JSON template with data
func (jtl *JSONTemplateLoader) RenderJSONTemplate(name string, data interface{}) (map[string]interface{}, error) {
	template, err := jtl.LoadJSONTemplate(name)
	if err != nil {
		return nil, err
	}

	// Process template with data
	result := jtl.processTemplate(template, data)
	return result, nil
}

// processTemplate processes template definitions with data
func (jtl *JSONTemplateLoader) processTemplate(template *JSONTemplate, data interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Copy template definitions
	if template.TemplateDefinitions != nil {
		for key, value := range template.TemplateDefinitions {
			result[key] = jtl.processValue(value, data)
		}
	}

	// Copy HTML structure
	if template.HTML != nil {
		result["html"] = jtl.processValue(template.HTML, data)
	}

	// Copy scripts
	if template.Scripts != nil {
		result["scripts"] = template.Scripts
	}

	// Copy doctype
	if template.Doctype != "" {
		result["doctype"] = template.Doctype
	}

	return result
}

// processValue recursively processes template values
func (jtl *JSONTemplateLoader) processValue(value interface{}, data interface{}) interface{} {
	switch v := value.(type) {
	case string:
		// Simple template processing - replace {{ .Field }} with data
		return jtl.processString(v, data)
	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, val := range v {
			result[key] = jtl.processValue(val, data)
		}
		return result
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, val := range v {
			result[i] = jtl.processValue(val, data)
		}
		return result
	default:
		return value
	}
}

// processString processes template strings
func (jtl *JSONTemplateLoader) processString(str string, data interface{}) string {
	// This is a simplified template processing
	// In a real implementation, you'd use a proper template engine
	result := str

	// Replace common template patterns
	if strings.Contains(str, "{{ .Title }}") {
		if title, ok := jtl.getField(data, "Title"); ok {
			result = strings.ReplaceAll(result, "{{ .Title }}", title)
		}
	}

	if strings.Contains(str, "{{ .Content }}") {
		if content, ok := jtl.getField(data, "Content"); ok {
			result = strings.ReplaceAll(result, "{{ .Content }}", content)
		}
	}

	// Add more template processing as needed
	return result
}

// getField extracts a field from data using reflection or type assertion
func (jtl *JSONTemplateLoader) getField(data interface{}, field string) (string, bool) {
	// Simplified field extraction
	// In real implementation, use reflection or type assertion
	if dataMap, ok := data.(map[string]interface{}); ok {
		if value, exists := dataMap[field]; exists {
			if str, ok := value.(string); ok {
				return str, true
			}
		}
	}
	return "", false
}

// ConvertJSONToHTML converts JSON template to HTML string
func (jtl *JSONTemplateLoader) ConvertJSONToHTML(jsonTemplate map[string]interface{}) (string, error) {
	// This is a simplified conversion
	// In real implementation, you'd build proper HTML structure

	var html strings.Builder

	// Add doctype
	if doctype, ok := jsonTemplate["doctype"].(string); ok {
		html.WriteString("<!DOCTYPE " + doctype + ">\n")
	}

	// Add HTML structure
	if htmlData, ok := jsonTemplate["html"].(map[string]interface{}); ok {
		html.WriteString(jtl.convertMapToHTML(htmlData))
	}

	return html.String(), nil
}

// convertMapToHTML converts map to HTML string
func (jtl *JSONTemplateLoader) convertMapToHTML(data map[string]interface{}) string {
	var html strings.Builder

	for key, value := range data {
		html.WriteString("<" + key)

		// Add attributes
		if attrs, ok := value.(map[string]interface{}); ok {
			for attrKey, attrValue := range attrs {
				if attrKey != "text" && attrKey != "content" {
					if str, ok := attrValue.(string); ok {
						html.WriteString(" " + attrKey + "=\"" + str + "\"")
					}
				}
			}
			html.WriteString(">")

			// Add text content
			if text, ok := attrs["text"].(string); ok {
				html.WriteString(text)
			}

			// Add nested elements
			for nestedKey, nestedValue := range attrs {
				if nestedKey != "text" && nestedKey != "content" && nestedKey != "style" {
					if nestedMap, ok := nestedValue.(map[string]interface{}); ok {
						html.WriteString(jtl.convertMapToHTML(map[string]interface{}{nestedKey: nestedMap}))
					} else if nestedArray, ok := nestedValue.([]interface{}); ok {
						for _, item := range nestedArray {
							if itemMap, ok := item.(map[string]interface{}); ok {
								html.WriteString(jtl.convertMapToHTML(map[string]interface{}{nestedKey: itemMap}))
							}
						}
					}
				}
			}
		} else if text, ok := value.(string); ok {
			html.WriteString(">" + text)
		} else {
			html.WriteString(">")
		}

		html.WriteString("</" + key + ">")
	}

	return html.String()
}

// Global JSON template loader instance
var jsonTemplateLoader = NewJSONTemplateLoader()

// Export jsonTemplateLoader for use in other packages
var JsonTemplateLoader = jsonTemplateLoader

// RenderJSONTemplate is a convenience function for rendering JSON templates
func RenderJSONTemplate(name string, data interface{}) (map[string]interface{}, error) {
	return jsonTemplateLoader.RenderJSONTemplate(name, data)
}

// LoadJSONTemplate is a convenience function for loading JSON templates
func LoadJSONTemplate(name string) (*JSONTemplate, error) {
	return jsonTemplateLoader.LoadJSONTemplate(name)
}
