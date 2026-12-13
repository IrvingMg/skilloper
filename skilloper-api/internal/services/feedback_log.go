package services

import (
	"encoding/json"
	"slices"

	"gorm.io/gorm"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

// writeFeedbackLog keeps the reasons of thumbs-down questions that were fixed, then trims the log.
func writeFeedbackLog(tx *gorm.DB, userID uint, fixed []models.Question) error {
	if len(fixed) == 0 {
		return nil
	}
	entries := make([]models.FeedbackLogEntry, 0, len(fixed))
	for _, q := range fixed {
		entry := models.FeedbackLogEntry{UserID: userID, Reasons: q.RatingReasons}
		if q.RatingNote != nil {
			entry.Note = *q.RatingNote
		}
		entries = append(entries, entry)
	}
	if err := tx.Create(&entries).Error; err != nil {
		return err
	}
	var oldest []uint
	if err := tx.Model(&models.FeedbackLogEntry{}).Where("user_id = ?", userID).
		Order("id DESC").Offset(models.MaxFeedbackLogEntries).Limit(1).Pluck("id", &oldest).Error; err != nil {
		return err
	}
	if len(oldest) == 0 {
		return nil
	}
	return tx.Where("user_id = ? AND id <= ?", userID, oldest[0]).Delete(&models.FeedbackLogEntry{}).Error
}

// fixedQuestions are the old thumbs-down questions whose content no new question has: edited, regenerated or removed.
func fixedQuestions(old, updated []models.Question) []models.Question {
	kept := make([]string, 0, len(updated))
	for _, q := range updated {
		kept = append(kept, questionContentKey(q))
	}
	var fixed []models.Question
	for _, q := range old {
		if q.Rating != nil && *q.Rating == models.RatingDown && !slices.Contains(kept, questionContentKey(q)) {
			fixed = append(fixed, q)
		}
	}
	return fixed
}

func questionContentKey(q models.Question) string {
	b, _ := json.Marshal([]string{
		q.QuestionType, q.QuestionText, q.AlternativeQuestions, q.Code, q.Language, q.Options,
		q.ExtraWrongAnswers, q.CorrectAnswers, q.OptionWordings, q.Explanation,
	})
	return string(b)
}
