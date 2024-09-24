package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"scream_server/models"
	"scream_server/util"
	"time"

	"github.com/gin-gonic/gin"
)

const GEMINI_UPDATE_PROFILE_AND_GENERATE_QUESTIONS_URL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-pro:generateContent?key="

func UpdateUserProfileAndGenerateQuestions(c *gin.Context) {
	// Get user ID from the context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	profile, err := models.GetUserProfile(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user profile"})
		return
	}

	chatHistory, err := models.GetChatHistorySince(userID.(uint), profile.LastUpdate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chat history"})
		return
	}

	// Truncate chat history to 20 messages
	if len(chatHistory) > 20 {
		chatHistory = chatHistory[len(chatHistory)-20:]
	}

	if len(chatHistory) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"message": "Profile is up to date!",
		})
		return
	}

	var recentQuestions []string
	if questions, exists := c.GetPostForm("recent_questions"); exists {
		if err := json.Unmarshal([]byte(questions), &recentQuestions); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid recent questions format"})
			return
		}
	}

	updatedProfile, questions, err := updateProfileAndGenerateQuestions(profile, chatHistory, recentQuestions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile and generate questions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Profile updated and questions generated successfully",
		"profile":   updatedProfile,
		"questions": questions,
	})
}

func updateProfileAndGenerateQuestions(profile models.UserProfile, chatHistory string, recentQuestions []string) (models.UserProfile, []string, error) {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]interface{}{
					{
						"text": util.GetUpdateProfileAndGenerateQuestionsPrompt(profile, chatHistory, recentQuestions),
					},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"response_mime_type": "application/json",
			"response_schema": map[string]interface{}{
				"type": "OBJECT",
				"properties": map[string]interface{}{
					"name":      map[string]string{"type": "STRING"},
					"interests": map[string]string{"type": "STRING"},
					"goals":     map[string]string{"type": "STRING"},
					"events":    map[string]string{"type": "STRING"},
					"questions": map[string]interface{}{
						"type": "ARRAY",
						"items": map[string]interface{}{
							"type": "STRING",
						},
					},
				},
			},
		},
	}

	result, err := sendGeminiRequest(requestBody, GEMINI_UPDATE_PROFILE_AND_GENERATE_QUESTIONS_URL)
	if err != nil {
		return profile, nil, err
	}

	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return profile, nil, fmt.Errorf("no content in API response")
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(result.Candidates[0].Content.Parts[0].Text), &response); err != nil {
		return profile, nil, fmt.Errorf("failed to parse content as JSON: %w", err)
	}

	// Update profile
	if name, ok := response["name"].(string); ok {
		profile.Name = name
	}
	if interests, ok := response["interests"].(string); ok {
		profile.Interests = interests
	}
	if goals, ok := response["goals"].(string); ok {
		profile.Goals = goals
	}
	if events, ok := response["events"].(string); ok {
		profile.Events = events
	}
	profile.LastUpdate = time.Now()

	if err := models.UpdateUserProfile(&profile); err != nil {
		return profile, nil, err
	}

	// Extract questions
	questions, ok := response["questions"].([]interface{})
	if !ok {
		return profile, nil, fmt.Errorf("failed to extract questions from API response")
	}

	questionStrings := make([]string, len(questions))
	for i, q := range questions {
		questionStrings[i] = q.(string)
	}

	return profile, questionStrings, nil
}

func sendGeminiRequest(requestBody map[string]interface{}, requestUrl string) (GeminiChatCompletionResponse, error) {
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return GeminiChatCompletionResponse{}, fmt.Errorf("failed to prepare request: %w", err)
	}

	resp, err := http.Post(
		requestUrl+GeminiApiKey,
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return GeminiChatCompletionResponse{}, fmt.Errorf("failed to send request to Gemini API: %w", err)
	}
	defer resp.Body.Close()

	var geminiResponse GeminiChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResponse); err != nil {
		return GeminiChatCompletionResponse{}, fmt.Errorf("failed to decode API response: %w", err)
	}

	return geminiResponse, nil
}
