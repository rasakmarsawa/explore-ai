package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

type askRequest struct {
	Message string `json:"message"`
}

type openRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openRouterRequest struct {
	Model    string              `json:"model"`
	Messages []openRouterMessage `json:"messages"`
}

type openRouterChoice struct {
	Message openRouterMessage `json:"message"`
}

type openRouterResponse struct {
	Choices []openRouterChoice `json:"choices"`
}

func Ask(c *gin.Context) {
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

	userContent := req.Message
	if strings.Contains(strings.ToLower(req.Message), "sales") {
		salesData, err := fetchSalesData()
		if err == nil {
			userContent = req.Message + "\n\nHere is the sales data:\n" + salesData
		}
	}

	body := openRouterRequest{
		Model: "openrouter/free",
		Messages: []openRouterMessage{
			{Role: "system", Content: "You are a helpful AI assistant."},
			{Role: "user", Content: userContent},
		},
	}

	payload, _ := json.Marshal(body)

	httpReq, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(payload))
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "upstream request failed"})
		return
	}
	defer resp.Body.Close()

	var orResp openRouterResponse
	if err := json.NewDecoder(resp.Body).Decode(&orResp); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to parse upstream response"})
		return
	}

	if len(orResp.Choices) == 0 {
		c.JSON(http.StatusBadGateway, gin.H{"error": "no choices returned"})
		return
	}

	c.String(http.StatusOK, orResp.Choices[0].Message.Content)
}

func fetchSalesData() (string, error) {
	resp, err := http.Get("http://localhost:8080/sales")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
