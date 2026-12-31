// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package biz_chat

import (
	"chatwiki/internal/app/chatwiki/i18n"
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/compose"
	"github.com/eino-contrib/jsonschema"
	"github.com/zhimaAi/go_tools/tool"
	"github.com/zhimaAi/llm_adaptor/v2/chat"
)

// Eino wraps these invokable tools before adapting them for streaming.
func clawbotToolArguments(lang string, out *ChatOutParam, workflows []chat.Tool) compose.ToolMiddleware {
	return compose.ToolMiddleware{
		Invokable: func(next compose.InvokableToolEndpoint) compose.InvokableToolEndpoint {
			return func(ctx context.Context, input *compose.ToolInput) (*compose.ToolOutput, error) {
				for _, workflow := range workflows {
					if workflow.Function.Name == input.Name {
						return next(ctx, input)
					}
				}
				for _, t := range out.functionTools {
					if t.Function.Name != input.Name {
						continue
					}
					if msg := clawbotArgumentError(lang, t.Function.Parameters, input.Arguments); msg != "" {
						return &compose.ToolOutput{Result: msg}, nil
					}
					break
				}
				return next(ctx, input)
			}
		},
	}
}

func clawbotArgumentError(lang string, parameters json.RawMessage, arguments string) string {
	var params jsonschema.Schema
	if tool.JsonDecodeUseNumber(string(parameters), &params) != nil || params.Properties == nil || params.Properties.Len() == 0 {
		return ""
	}
	var args map[string]any
	if tool.JsonDecodeUseNumber(arguments, &args) != nil || args == nil {
		return i18n.Show(lang, "clawbot_tool_arguments_object")
	}
	path, expected := clawbotObjectArgumentError(&params, args)
	if expected != nil {
		return i18n.Show(lang, "clawbot_tool_arg_type_error", path, clawbotArgumentTypeName(lang, expected))
	}
	return ""
}

func clawbotObjectArgumentError(param *jsonschema.Schema, obj map[string]any) (string, *jsonschema.Schema) {
	if param.Properties == nil {
		return "", nil
	}
	for field := param.Properties.Oldest(); field != nil; field = field.Next() {
		// Match the case-insensitive JSON field lookup used by Go structs.
		for name, value := range obj {
			if !strings.EqualFold(name, field.Key) {
				continue
			}
			path, expected := clawbotArgumentTypeError(field.Value, value)
			if expected == nil {
				continue
			}
			if path == "" {
				return field.Key, expected
			}
			return field.Key + "." + path, expected
		}
	}
	return "", nil
}

// A mismatch returns the relative field path and its expected schema.
// An empty path means the value itself has the wrong type.
func clawbotArgumentTypeError(param *jsonschema.Schema, value any) (string, *jsonschema.Schema) {
	if param == nil {
		return "", nil
	}
	var valid bool
	switch param.Type {
	case "string":
		_, valid = value.(string)
	case "integer":
		if number, ok := value.(json.Number); ok {
			_, err := strconv.Atoi(number.String())
			valid = err == nil
		}
	case "number":
		_, valid = value.(json.Number)
	case "boolean":
		_, valid = value.(bool)
	case "null":
		valid = value == nil
	case "object":
		if obj, ok := value.(map[string]any); ok {
			return clawbotObjectArgumentError(param, obj)
		}
	case "array":
		items, ok := value.([]any)
		if !ok {
			return "", param
		}
		if param.Items == nil {
			return "", nil
		}
		for _, item := range items {
			path, expected := clawbotArgumentTypeError(param.Items, item)
			if path != "" {
				return path, expected
			}
			if expected != nil {
				return "", param
			}
		}
		return "", nil
	default:
		return "", nil
	}
	if !valid {
		return "", param
	}
	return "", nil
}

func clawbotArgumentTypeName(lang string, param *jsonschema.Schema) string {
	depth := 0
	for param.Type == "array" && param.Items != nil && param.Items.Type != "" {
		depth++
		param = param.Items
	}
	name := i18n.Show(lang, "clawbot_tool_type_"+param.Type)
	switch depth {
	case 0:
		return name
	case 1:
		return i18n.Show(lang, "clawbot_tool_type_array_of", name)
	default:
		return i18n.Show(lang, "clawbot_tool_type_multi_array", depth, name)
	}
}
