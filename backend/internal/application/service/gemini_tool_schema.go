package service

import (
	"encoding/json"
	"sort"
	"strings"
)

func cleanToolSchema(schema any) any {
	return cleanToolSchemaNode(schema, true)
}

// vertexSchemaFields 是 Vertex AI v1 Schema 类型的字段，其它关键字会被上游以 400 拒收
// （如 Unknown name "propertyNames"），见 https://docs.cloud.google.com/vertex-ai/docs/reference/rest/v1/Schema
var vertexSchemaFields = map[string]bool{
	"type": true, "format": true, "title": true, "description": true, "nullable": true, "default": true,
	"items": true, "minItems": true, "maxItems": true, "enum": true, "properties": true, "propertyOrdering": true,
	"required": true, "minProperties": true, "maxProperties": true, "minimum": true, "maximum": true,
	"minLength": true, "maxLength": true, "pattern": true, "example": true, "anyOf": true,
	"additionalProperties": true, "ref": true, "defs": true,
}

// vertexSchemaFormats 是同一参考页按类型列出的 format 取值。
var vertexSchemaFormats = map[string]map[string]bool{
	"STRING":  {"email": true, "byte": true, "date": true, "date-time": true, "password": true, "enum": true},
	"NUMBER":  {"float": true, "double": true},
	"INTEGER": {"int32": true, "int64": true},
}

func cleanToolSchemaNode(schema any, schemaNode bool) any {
	return cleanToolSchemaNodeForTarget(schema, schemaNode, false)
}
func cleanToolSchemaNodeForTarget(schema any, schemaNode, vertex bool) any {
	if schema == nil {
		return nil
	}

	switch v := schema.(type) {
	case map[string]any:
		if !schemaNode {
			cleaned := make(map[string]any, len(v))
			for key, value := range v {
				cleaned[key] = cleanToolSchemaNodeForTarget(value, false, vertex)
			}
			return cleaned
		}

		cleaned := make(map[string]any)
		dropped := make(map[string]any)
		for key, value := range v {
			// 跳过不支持的字段
			if key == "$schema" || key == "$id" || key == "$ref" ||
				key == "$defs" || key == "definitions" ||
				key == "additionalProperties" || key == "patternProperties" || (!vertex && key == "minLength") ||
				(!vertex && (key == "maxLength" || key == "minItems" || key == "maxItems")) || key == "exclusiveMinimum" ||
				key == "deprecated" || key == "examples" {
				continue
			}
			// const 在下方折算为 enum。
			if key == "const" {
				continue
			}
			if key == "oneOf" {
				if _, hasAnyOf := v["anyOf"]; !hasAnyOf {
					key = "anyOf"
				}
			}
			if !vertexSchemaFields[key] {
				dropped[key] = value
				continue
			}

			switch key {
			case "properties", "defs":
				if propertySchemas, ok := value.(map[string]any); ok {
					cleanedProperties := make(map[string]any, len(propertySchemas))
					for propertyName, propertySchema := range propertySchemas {
						cleanedProperties[propertyName] = cleanToolSchemaNodeForTarget(propertySchema, true, vertex)
					}
					cleaned[key] = cleanedProperties
				} else {
					cleaned[key] = cleanToolSchemaNodeForTarget(value, false, vertex)
				}
			case "items":
				cleaned[key] = cleanToolSchemaNodeForTarget(value, true, vertex)
			case "anyOf":
				if schemas, ok := value.([]any); ok {
					cleanedSchemas := make([]any, len(schemas))
					for i, childSchema := range schemas {
						cleanedSchemas[i] = cleanToolSchemaNodeForTarget(childSchema, true, vertex)
					}
					cleaned[key] = cleanedSchemas
				} else {
					cleaned[key] = cleanToolSchemaNodeForTarget(value, false, vertex)
				}
			default:
				cleaned[key] = cleanToolSchemaNodeForTarget(value, false, vertex)
			}
		}
		if constValue, exists := v["const"]; exists {
			if stringValue, ok := constValue.(string); ok {
				if originalEnum, hasEnum := v["enum"].([]any); hasEnum {
					intersection := make([]any, 0, 1)
					for _, value := range originalEnum {
						if enumString, ok := value.(string); ok && enumString == stringValue {
							intersection = append(intersection, stringValue)
							break
						}
					}
					cleaned["enum"] = intersection
				} else {
					cleaned["enum"] = []any{stringValue}
				}
				if _, hasType := cleaned["type"]; !hasType {
					cleaned["type"] = "STRING"
				}
			}
			// Non-string constants are unsupported: omit the constant, retain the
			// original type, and do not stringify the constant or infer a type.
			delete(cleaned, "const")
		}
		if enum, ok := cleaned["enum"].([]any); ok {
			if normalized, ok := normalizeGeminiEnum(enum); ok {
				cleaned["enum"] = normalized
			} else {
				delete(cleaned, "enum")
			}
		}
		// 规范化 type 字段为大写
		if typeVal, ok := cleaned["type"].(string); ok {
			cleaned["type"] = strings.ToUpper(typeVal)
		} else if typeValues, ok := cleaned["type"].([]any); ok {
			for _, typeValue := range typeValues {
				typeName, ok := typeValue.(string)
				if ok && !strings.EqualFold(typeName, "null") {
					cleaned["type"] = strings.ToUpper(typeName)
					break
				}
			}
			if _, ok := cleaned["type"].([]any); ok {
				delete(cleaned, "type")
			}
		}
		if cleaned["type"] == "INTEGER" {
			if minimum, ok := incrementIntegralSchemaBound(v["exclusiveMinimum"]); ok {
				if existing, exists := cleaned["minimum"]; !exists || schemaNumberLess(existing, minimum) {
					cleaned["minimum"] = minimum
				}
			}
		}
		if format, ok := cleaned["format"].(string); ok {
			typeName, _ := cleaned["type"].(string)
			if !vertexSchemaFormats[typeName][format] {
				dropped["format"] = format
				delete(cleaned, "format")
			}
		}
		if !vertex {
			appendDroppedSchemaConstraints(cleaned, dropped)
		}
		return cleaned
	case []any:
		cleaned := make([]any, len(v))
		for i, item := range v {
			cleaned[i] = cleanToolSchemaNodeForTarget(item, schemaNode, vertex)
		}
		return cleaned
	default:
		return v
	}
}

func appendDroppedSchemaConstraints(schema map[string]any, dropped map[string]any) {
	keys := make([]string, 0, len(dropped))
	for key := range dropped {
		if !strings.HasPrefix(key, "$") {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return
	}
	sort.Strings(keys)
	hints := make([]string, 0, len(keys))
	for _, key := range keys {
		value, isString := dropped[key].(string)
		if !isString {
			encoded, err := json.Marshal(dropped[key])
			if err != nil {
				continue
			}
			value = string(encoded)
		}
		hints = append(hints, key+": "+value)
	}
	hint := "[Constraint: " + strings.Join(hints, ", ") + "]"
	if description, _ := schema["description"].(string); strings.TrimSpace(description) != "" {
		hint = description + " " + hint
	}
	schema["description"] = hint
}
