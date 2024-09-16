package controllers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Part struct {
	Text string `json:"text"`
}
type Message struct {
	Parts []Part `json:"parts"`
	Role  string `json:"role"`
}
type ChatRequest struct {
	History           []Message `json:"history"`
	Message           string    `json:"message"`
	SystemInstruction []Part    `json:"system_instruction"`
}
type Content struct {
	Role  string `json:"role"`
	Parts []Part `json:"parts"`
}
type GeminiChatCompletionPayload struct {
	Contents          []Content `json:"contents"`
	SystemInstruction []Part    `json:"system_instruction"`
}

const GEMINI_API_URL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:streamGenerateContent?alt=sse&key="

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func ChatCompletion(c *gin.Context) {
	var chatReq ChatRequest
	if err := c.ShouldBindJSON(&chatReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var contents []Content
	var system_instruction []Part
	for _, msg := range chatReq.History {
		contents = append(contents, Content{
			Role:  msg.Role,
			Parts: msg.Parts,
		})
	}
	contents = append(contents, Content{
		Role: "user",
		Parts: []Part{
			{Text: chatReq.Message},
		},
	})

	payload := GeminiChatCompletionPayload{
		Contents:          contents,
		SystemInstruction: chatReq.SystemInstruction,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal payload"})
		return
	}

	// Make the HTTP request
	req, err := http.NewRequest(
		"POST",
		GEMINI_API_URL+os.Getenv("GEMINI_API_KEY"),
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

				// Try to parse the JSON response
				var response struct {
					Candidates []struct {
						Content struct {
							Parts []struct {
								Text string `json:"text"`
							} `json:"parts"`
						} `json:"content"`
					} `json:"candidates"`
				}
				if err := json.Unmarshal([]byte(eventData), &response); err != nil {
					log.Println("Error parsing JSON:", err)
					continue
				}

				// Extract and encode the text parts
				for _, candidate := range response.Candidates {
					for _, part := range candidate.Content.Parts {
						// Removed the 1-second delay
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
}
