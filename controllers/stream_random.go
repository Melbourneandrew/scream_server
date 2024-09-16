package controllers

import (
	"io"

	"github.com/gin-gonic/gin"
)

func StreamRandom(c *gin.Context) {
	var jsonBody struct {
		Text string `json:"text"`
	}

	if err := c.BindJSON(&jsonBody); err != nil {
		c.String(400, "Invalid JSON")
		return
	}

	text := jsonBody.Text
	chunkSize := 50 // Define the size of each chunk
	index := 0      // Initialize index to keep track of the current position

	c.Stream(func(w io.Writer) bool {
		if index >= len(text) {
			return false // Stop streaming when all text is sent
		}

		end := index + chunkSize
		if end > len(text) {
			end = len(text)
		}

		w.Write([]byte(text[index:end]))
		index = end // Update index to the next chunk

		return true // Continue streaming
	})
}
