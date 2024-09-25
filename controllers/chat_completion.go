package controllers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"scream_server/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type GeminiChatCompletionPayload struct {
	SystemInstruction struct {
		Parts struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"system_instruction"`
	Contents []struct {
		Role  string `json:"role"`
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"contents"`
	GenerationConfig struct {
		StopSequences    []string               `json:"stopSequences,omitempty"`
		ResponseMimeType string                 `json:"responseMimeType,omitempty"`
		ResponseSchema   map[string]interface{} `json:"responseSchema,omitempty"`
		CandidateCount   int                    `json:"candidateCount,omitempty"`
		MaxOutputTokens  int                    `json:"maxOutputTokens,omitempty"`
		Temperature      float64                `json:"temperature,omitempty"`
		TopP             float64                `json:"topP,omitempty"`
		TopK             int                    `json:"topK,omitempty"`
		PresencePenalty  float64                `json:"presencePenalty,omitempty"`
		FrequencyPenalty float64                `json:"frequencyPenalty,omitempty"`
		ResponseLogprobs bool                   `json:"responseLogprobs,omitempty"`
		Logprobs         int                    `json:"logprobs,omitempty"`
	} `json:"generationConfig,omitempty"`
}

type GeminiChatCompletionResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
			Role string `json:"role"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
		Index        int    `json:"index"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

const GEMINI_API_URL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:streamGenerateContent?alt=sse&key="

var GeminiApiKey string

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func ChatCompletion(c *gin.Context) {
	var chatReq GeminiChatCompletionPayload
	if err := c.ShouldBindJSON(&chatReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		log.Println("User ID not found in context. Failed to save chat message.")
	} else {
		userMessage := chatReq.Contents[len(chatReq.Contents)-1].Parts[0].Text
		go models.SaveChatMessageToDB(userID.(uint), userMessage, true, 0, 0)
	}

	// Limit chat messages to the last 5 and 1000 characters each
	if len(chatReq.Contents) > 5 {
		chatReq.Contents = chatReq.Contents[len(chatReq.Contents)-5:]
	}
	for i, content := range chatReq.Contents {
		if len(content.Parts) > 0 && len(content.Parts[0].Text) > 1000 {
			chatReq.Contents[i].Parts[0].Text = content.Parts[0].Text[:1000]
		}
	}

	payloadBytes, err := json.Marshal(chatReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal payload"})
		return
	}

	// Make the HTTP request
	req, err := http.NewRequest(
		"POST",
		GEMINI_API_URL+GeminiApiKey,
		bytes.NewBuffer(payloadBytes),
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send request to gemini api: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		c.JSON(resp.StatusCode, gin.H{
			"error": "Gemini API sent HTTP status: " +
				resp.Status + ". Failed request body:" + string(bodyBytes),
		})
		return
	}
	var assistantResponseBuffer strings.Builder
	responseTokenCount := 0
	promptTokenCount := 0

	c.Stream(func(w io.Writer) bool {
		scanner := bufio.NewScanner(resp.Body)
		encoder := json.NewEncoder(w)
		flusher, ok := w.(http.Flusher)
		if !ok {
			log.Println("Response writer does not support flushing")
			return false
		}
		for scanner.Scan() {
			line := scanner.Text()

			// SSE typically starts with "data: " for each event
			if strings.HasPrefix(line, "data: ") {
				// Remove the "data: " prefix
				eventData := strings.TrimPrefix(line, "data: ")
				// Print out the event data

				// Try to parse the JSON response
				var response GeminiChatCompletionResponse
				if err := json.Unmarshal([]byte(eventData), &response); err != nil {
					log.Println("Error parsing JSON:", err)
					continue
				}

				// Extract and encode the text parts
				for _, candidate := range response.Candidates {
					for _, part := range candidate.Content.Parts {
						assistantResponseBuffer.WriteString(part.Text)
						responseTokenCount = response.UsageMetadata.CandidatesTokenCount
						promptTokenCount = response.UsageMetadata.PromptTokenCount

						if err := encoder.Encode(part.Text); err != nil {
							log.Println("Error encoding response:", err)
							return false
						}
						flusher.Flush() // Flush the response writer
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			log.Println("Error reading SSE stream:", err)
			return false
		}
		return false
	})

	userID, exists = c.Get("user_id")
	if !exists {
		log.Println("User ID not found in context. Failed to save chat message.")
		return
	}
	go models.SaveChatMessageToDB(userID.(uint), assistantResponseBuffer.String(), false, responseTokenCount, promptTokenCount)

}

func InitializeGeminiAPIKey() {
	GeminiApiKey = os.Getenv("GEMINI_API_KEY")
}
