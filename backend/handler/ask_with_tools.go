package handler

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type openRouterToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type openRouterMessageTool struct {
	Role       string               `json:"role"`
	Content    string               `json:"content"`
	ToolCallID string               `json:"tool_call_id,omitempty"`
	ToolCalls  []openRouterToolCall `json:"tool_calls"`
}

type openRouterToolDef struct {
	Type     string `json:"type"`
	Function struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Parameters  struct {
			Type       string   `json:"type"`
			Properties any      `json:"properties"`
			Required   []string `json:"required"`
		} `json:"parameters"`
	} `json:"function"`
}

type openRouterRequestTools struct {
	Model    string                  `json:"model"`
	Messages []openRouterMessageTool `json:"messages"`
	Tools    []openRouterToolDef     `json:"tools"`
}

type openRouterResponseTools struct {
	Choices []openRouterChoiceTools `json:"choices"`
}

type openRouterChoiceTools struct {
	Message openRouterMessageTool `json:"message"`
}

func AskWithTools(c *gin.Context) {
	var req askRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "OPENROUTER_API_KEY not set"})
		return
	}

	tools := []openRouterToolDef{
		{
			Type: "function",
			Function: struct {
				Name        string `json:"name"`
				Description string `json:"description"`
				Parameters  struct {
					Type       string   `json:"type"`
					Properties any      `json:"properties"`
					Required   []string `json:"required"`
				} `json:"parameters"`
			}{
				Name:        "get_sales",
				Description: "Get sales data rows",
				Parameters: struct {
					Type       string   `json:"type"`
					Properties any      `json:"properties"`
					Required   []string `json:"required"`
				}{
					Type:       "object",
					Properties: nil,
					Required:   nil,
				},
			},
		},
	}

	messages := []openRouterMessageTool{
		{Role: "system", Content: "You are a helpful AI assistant."},
		{Role: "user", Content: req.Message},
	}

	finalContent := ""
	for i := 0; i < 10; i++ {
		msg, err := callOpenRouterWithTools(apiKey, messages, tools)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		log.Printf("[ask_with_tools] iteration %d: content_len=%d tool_calls=%d", i, len(msg.Content), len(msg.ToolCalls))

		if len(msg.ToolCalls) == 0 {
			finalContent = msg.Content
			break
		}

		log.Printf("[ask_with_tools] tool calls requested: %d", len(msg.ToolCalls))
		messages = append(messages, msg)

		toolResults := []openRouterMessageTool{}
		for _, tc := range msg.ToolCalls {
			log.Printf("[ask_with_tools] executing tool: %s", tc.Function.Name)
			if tc.Function.Name == "get_sales" {
				rows := generateSalesRows()
				rowsJSON, _ := json.Marshal(rows)
				toolResults = append(toolResults, openRouterMessageTool{
					Role:       "tool",
					Content:    string(rowsJSON),
					ToolCallID: tc.ID,
				})
			}
		}
		messages = append(messages, toolResults...)
	}

	if finalContent == "" {
		log.Printf("[ask_with_tools] no final content returned")
		c.JSON(http.StatusBadGateway, gin.H{"error": "no final content from OpenRouter"})
		return
	}

	c.String(http.StatusOK, finalContent)
}

func callOpenRouterWithTools(apiKey string, messages []openRouterMessageTool, tools []openRouterToolDef) (openRouterMessageTool, error) {
	body := openRouterRequestTools{
		Model:    "openrouter/free",
		Messages: messages,
		Tools:    tools,
	}

	payload, _ := json.Marshal(body)

	httpReq, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(payload))
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return openRouterMessageTool{}, err
	}
	defer resp.Body.Close()

	var orResp openRouterResponseTools
	if err := json.NewDecoder(resp.Body).Decode(&orResp); err != nil {
		return openRouterMessageTool{}, err
	}

	if len(orResp.Choices) == 0 {
		return openRouterMessageTool{}, nil
	}

	return orResp.Choices[0].Message, nil
}
