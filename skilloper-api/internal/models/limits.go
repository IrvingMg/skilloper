package models

const (
	MinOptionsLimit   = 2
	MaxOptionsLimit   = 8
	DefaultMaxOptions = 4

	MaxQuestionsPerQuiz = 100

	MaxTitleLength       = 255
	MaxDescriptionLength = 1000

	MaxAlternativeQuestions = 10
	MaxExtraWrongAnswers    = 20

	MaxRatingNoteLength = 500

	MaxGenerationFocusLength  = 500
	MaxGenerationReasonLength = 500

	// MaxGenerationInstructionsLength counts characters, not bytes.
	MaxGenerationInstructionsLength = 1000
	MaxFeedbackLogEntries           = 200
	MaxUsualDislikeNotes            = 10
	MaxLikedFromOtherQuizzes        = 5

	StaleAttemptHours = 24

	ScorePercentage   = 100
	RecentScoresShown = 5
	LowScoreBelow     = 60
	HighScoreFrom     = 80

	MaxImportFileSize  = 10 * 1024 * 1024
	MaxRequestBodySize = 1 * 1024 * 1024
)

const (
	FormatJSON = "json"
)
