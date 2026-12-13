// Centralized limits for quiz validation
// Keep in sync with Go API limits in internal/models/limits.go

class QuizLimits {
  QuizLimits._(); // Prevent instantiation

  // Options per question
  static const int minOptions = 2;
  static const int maxOptions = 8;
  static const int defaultMaxOptions = 4;

  // Questions per quiz
  static const int maxQuestionsPerQuiz = 100;

  // Field lengths
  static const int maxTitleLength = 255;
  static const int maxDescriptionLength = 1000;

  // Alternative fields (for question variety)
  static const int maxAlternativeQuestions = 10;
  static const int maxAlternativeOptions = 20;

  static const int maxRatingNoteLength = 500;
}

// Quiz generation limits; the size and question limits are Server settings, read from the current user
class GenerationLimits {
  GenerationLimits._();

  static const int defaultQuestions = 10;
  static const int maxFocusLength = 500;
  static const int maxInstructionsLength = 1000;

  /// Rough size of a printed page of plain text, for the size indicator.
  static const int bytesPerPage = 3000;

  static const List<String> studyNotesExtensions = ['md', 'txt'];
}

// Question type constants
// Keep in sync with Go API constants in internal/models/quiz.go
class QuestionTypes {
  QuestionTypes._(); // Prevent instantiation

  static const String singleChoice = 'single_choice';
  static const String multipleChoice = 'multiple_choice';
}
