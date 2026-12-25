package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

type quizAnswer struct {
	QuizID uint `json:"quiz_id"`
	Answer int  `json:"answer"`
}

func (h *Handler) SubmitQuiz(c *gin.Context) {
	var req struct {
		Answers   []quizAnswer `json:"answers"`
		VisitorID string       `json:"visitor_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if len(req.Answers) == 0 {
		badRequest(c, "请先作答")
		return
	}
	ids := make([]uint, 0, len(req.Answers))
	for _, a := range req.Answers {
		ids = append(ids, a.QuizID)
	}
	var quizzes []models.Quiz
	h.DB.Where("id IN ?", ids).Find(&quizzes)
	quizMap := map[uint]models.Quiz{}
	for _, q := range quizzes {
		quizMap[q.ID] = q
	}

	results := make([]gin.H, 0, len(req.Answers))
	correct := 0
	valid := 0
	var chapterID uint
	user := currentUser(c)
	attempts := make([]models.QuizAttempt, 0, len(req.Answers))
	for _, ans := range req.Answers {
		quiz, exists := quizMap[ans.QuizID]
		if !exists {
			continue
		}
		if chapterID == 0 {
			chapterID = quiz.ChapterID
		}
		valid++
		isCorrect := ans.Answer == quiz.Answer
		if isCorrect {
			correct++
		}
		results = append(results, gin.H{
			"quiz_id":        quiz.ID,
			"correct":        isCorrect,
			"answer":         ans.Answer,
			"correct_answer": quiz.Answer,
			"explanation":    quiz.Explanation,
		})
		if user != nil {
			attempts = append(attempts, models.QuizAttempt{
				UserID:  user.ID,
				QuizID:  quiz.ID,
				Answer:  ans.Answer,
				Correct: isCorrect,
			})
			recordWrongQuestions(h.DB, user.ID, quiz, isCorrect)
		}
	}
	if valid == 0 {
		badRequest(c, "题目不存在")
		return
	}
	if len(attempts) > 0 {
		_ = h.DB.Create(&attempts).Error
	}
	score := 0
	if valid > 0 {
		score = correct * 100 / valid
	}
	h.recordEvent(c, eventQuizSubmit, chapterID, int64(score), "", req.VisitorID)
	if user != nil {
		h.emitWebhook("quiz.submitted", gin.H{
			"user_id":    user.ID,
			"username":   user.Username,
			"chapter_id": chapterID,
			"total":      valid,
			"correct":    correct,
			"score":      score,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"total":   valid,
		"correct": correct,
		"score":   score,
		"results": results,
	})
}
