package services

import (
	"encoding/json"
	"slices"
	"time"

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

// fixedQuestions pairs the old thumbs-down questions whose content is gone with new questions
// sent back without a Rating: each pair is a question that was edited or regenerated. A removed
// question has no new one to pair with, so it isn't counted.
func fixedQuestions(old, updated []models.Question) []models.Question {
	oldKeys := make([]string, 0, len(old))
	for _, q := range old {
		oldKeys = append(oldKeys, questionContentKey(q))
	}
	newKeys := make([]string, 0, len(updated))
	replacements := 0
	for _, q := range updated {
		key := questionContentKey(q)
		newKeys = append(newKeys, key)
		if q.Rating == nil && !slices.Contains(oldKeys, key) {
			replacements++
		}
	}
	var fixed []models.Question
	for i, q := range old {
		if len(fixed) == replacements {
			break
		}
		if q.Rating != nil && *q.Rating == models.RatingDown && !slices.Contains(newKeys, oldKeys[i]) {
			fixed = append(fixed, q)
		}
	}
	return fixed
}

// keepRatedAt keeps when each Rating was given across a save, which recreates every question:
// an unchanged question with the same Rating keeps its time, any other Rating is new.
func keepRatedAt(old, updated []models.Question) {
	ratedAt := make(map[string]*time.Time, len(old))
	for _, q := range old {
		if q.Rating != nil {
			ratedAt[questionContentKey(q)+*q.Rating] = q.RatedAt
		}
	}
	now := time.Now()
	for i := range updated {
		q := &updated[i]
		if q.Rating == nil {
			continue
		}
		if at := ratedAt[questionContentKey(*q)+*q.Rating]; at != nil {
			q.RatedAt = at
		} else {
			q.RatedAt = &now
		}
	}
}

func questionContentKey(q models.Question) string {
	b, _ := json.Marshal([]string{
		q.QuestionType, q.QuestionText, q.AlternativeQuestions, q.Code, q.Language, q.Options,
		q.ExtraWrongAnswers, q.CorrectAnswers, q.OptionWordings, q.Explanation,
	})
	return string(b)
}
