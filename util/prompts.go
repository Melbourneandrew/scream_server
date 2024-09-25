package util

import (
	"fmt"
	"scream_server/models"
	"strings"
)

const UpdateProfileAndGenerateQuestionsPrompt = `
Think deeply about the provided chat history. Use this to update the profile for the user who the chat history belongs to. The profile has a number of fields that can be updated. Here is a description of each field:
* Name: The user's name
* Interests: This captures the users hobbies, passions, or topics they enjoy discussing.
* Goals: This captures the user's goals, both short term and long term.
* Events: This captures events the user has planned for the future. This could be one off events or recurring events. Include information about when the event is, who is attending, and what the event is. Remove events that have already happened.

Condense any parts of these items that seem to be related.
As well as updating the profile, generate 5 short, engaging questions to start a conversation. These should be based on the chat history and the current profile. Some of the questions should help clarify and expand the user profile. One of the questions should be fun! Do not repeat any recent questions.

Current Profile:
%+v

Chat History:
%s

%s
`

func GetUpdateProfileAndGenerateQuestionsPrompt(profile models.UserProfile, chatHistory string, recentQuestions []string) string {
	recentQuestionsPrompt := ""
	if len(recentQuestions) > 0 {
		recentQuestionsPrompt = "Recent questions (do not ask these again): " + strings.Join(recentQuestions, ", ")
	}
	prompt := fmt.Sprintf(UpdateProfileAndGenerateQuestionsPrompt, profile.ToPromptString(), chatHistory, recentQuestionsPrompt)
	fmt.Println(prompt)
	return prompt
}
