import '../constants/limits.dart';
import 'generation.dart';
import 'quiz.dart';
import 'rating.dart';

class DraftQuestion {
  String question;
  List<String> alternativeQuestions;
  List<String> options;
  List<String> extraWrongAnswers;
  List<int> correctAnswers;
  List<List<String>> optionWordings;
  String explanation;
  String code;
  String language;
  String questionType;

  /// Current Rating ('up' or 'down'), kept through saves until the question changes.
  String? rating;
  List<String> ratingReasons;
  String? ratingNote;

  /// Added by "generate more" and not saved yet.
  bool isNew;

  /// Replaced by "regenerate" and not saved yet.
  bool isReplaced;

  DraftQuestion({
    this.question = '',
    List<String>? alternativeQuestions,
    List<String>? options,
    List<String>? extraWrongAnswers,
    List<int>? correctAnswers,
    List<List<String>>? optionWordings,
    this.explanation = '',
    this.code = '',
    this.language = '',
    this.questionType = 'single_choice',
    this.rating,
    List<String>? ratingReasons,
    this.ratingNote,
    this.isNew = false,
    this.isReplaced = false,
  }) : ratingReasons = ratingReasons ?? [],
       alternativeQuestions = alternativeQuestions ?? [],
       options = options ?? ['', ''],
       extraWrongAnswers = extraWrongAnswers ?? [],
       correctAnswers = correctAnswers ?? [],
       optionWordings = optionWordings ?? [];

  bool get isMultipleChoice => questionType == QuestionTypes.multipleChoice;

  bool get needsFixing => rating == 'down';

  /// The thumbs down's reasons and note as text, or '' without a thumbs down.
  String get ratingDescription => needsFixing
      ? ThumbsDownDetails(reasons: ratingReasons, note: ratingNote).describe()
      : '';

  void setRating(
    String? value, [
    ThumbsDownDetails details = const ThumbsDownDetails(),
  ]) {
    rating = value;
    ratingReasons = value == 'down' ? List.of(details.reasons) : [];
    final note = details.note?.trim() ?? '';
    ratingNote = value == 'down' && note.isNotEmpty ? note : null;
  }

  int? get singleAnswer =>
      correctAnswers.length == 1 ? correctAnswers.first : null;

  void setSingleAnswer(int answer) {
    correctAnswers = [answer];
  }

  void toggleAnswer(int answer) {
    if (correctAnswers.contains(answer)) {
      correctAnswers.remove(answer);
    } else {
      correctAnswers.add(answer);
      correctAnswers.sort();
    }
  }

  bool get isValid => validationError == null;

  String? get validationError {
    if (question.trim().isEmpty) {
      return 'Question text required';
    }
    final nonEmptyOptions = options.where((o) => o.trim().isNotEmpty).length;
    if (nonEmptyOptions < 2) {
      return 'At least 2 options required';
    }
    if (correctAnswers.isEmpty) {
      return 'Select correct answer';
    }
    // Check all answers are valid indices
    final validOptions = options
        .asMap()
        .entries
        .where((e) => e.value.trim().isNotEmpty)
        .map((e) => e.key + 1)
        .toList();
    if (!correctAnswers.every(validOptions.contains)) {
      return 'Invalid answer selection';
    }
    return null;
  }

  void addOption() {
    if (options.length < QuizLimits.maxOptions) {
      options.add('');
      optionWordings.add([]);
    }
  }

  void removeOption(int index) {
    if (options.length > QuizLimits.minOptions) {
      options.removeAt(index);
      if (index < optionWordings.length) {
        optionWordings.removeAt(index);
      }
      final removed = index + 1;
      correctAnswers = correctAnswers
          .where((a) => a != removed)
          .map((a) => a > removed ? a - 1 : a)
          .toList();
    }
  }

  Map<String, dynamic> toJson() {
    final nonEmptyOptions = <String>[];
    final indexMapping = <int, int>{};

    for (var i = 0; i < options.length; i++) {
      if (options[i].trim().isNotEmpty) {
        nonEmptyOptions.add(options[i]);
        indexMapping[i + 1] = nonEmptyOptions.length - 1;
      }
    }

    final remappedAnswers = correctAnswers
        .where(indexMapping.containsKey)
        .map((a) => indexMapping[a]!)
        .toList();

    if (remappedAnswers.isEmpty) {
      throw StateError(
        'No valid answers after remapping - call isValid before toJson',
      );
    }

    final json = <String, dynamic>{
      'question': question,
      'options': nonEmptyOptions,
      'question_type': questionType,
      'correct_answers': remappedAnswers,
    };

    final nonEmptyAltQuestions = alternativeQuestions
        .where((q) => q.trim().isNotEmpty)
        .toList();
    if (nonEmptyAltQuestions.isNotEmpty) {
      json['alternative_questions'] = nonEmptyAltQuestions;
    }

    final nonEmptyExtraWrongAnswers = extraWrongAnswers
        .where((o) => o.trim().isNotEmpty)
        .toList();
    if (nonEmptyExtraWrongAnswers.isNotEmpty) {
      json['extra_wrong_answers'] = nonEmptyExtraWrongAnswers;
    }

    final filteredWordings = optionWordings
        .map((v) => v.where((s) => s.trim().isNotEmpty).toList())
        .toList();
    if (filteredWordings.any((v) => v.isNotEmpty)) {
      json['option_wordings'] = filteredWordings;
    }

    if (explanation.trim().isNotEmpty) {
      json['explanation'] = explanation;
    }
    if (code.trim().isNotEmpty) {
      json['code'] = code;
    }
    if (language.trim().isNotEmpty) {
      json['language'] = language;
    }
    if (rating != null) {
      json['rating'] = rating;
      if (needsFixing && ratingReasons.isNotEmpty) {
        json['rating_reasons'] = ratingReasons;
      }
      if (needsFixing && ratingNote != null && ratingNote!.trim().isNotEmpty) {
        json['rating_note'] = ratingNote;
      }
    }

    return json;
  }

  /// Whether the question's content (not its Rating or markers) matches [other].
  bool sameContentAs(DraftQuestion other) {
    bool listEq<T>(List<T> a, List<T> b) =>
        a.length == b.length &&
        Iterable<int>.generate(a.length).every((i) => a[i] == b[i]);
    return question == other.question &&
        questionType == other.questionType &&
        explanation == other.explanation &&
        code == other.code &&
        language == other.language &&
        listEq(options, other.options) &&
        listEq(correctAnswers, other.correctAnswers) &&
        listEq(alternativeQuestions, other.alternativeQuestions) &&
        listEq(extraWrongAnswers, other.extraWrongAnswers) &&
        optionWordings.length == other.optionWordings.length &&
        Iterable<int>.generate(
          optionWordings.length,
        ).every((i) => listEq(optionWordings[i], other.optionWordings[i]));
  }

  DraftQuestion copy() {
    return DraftQuestion(
      question: question,
      alternativeQuestions: List.from(alternativeQuestions),
      options: List.from(options),
      extraWrongAnswers: List.from(extraWrongAnswers),
      correctAnswers: List.from(correctAnswers),
      optionWordings: optionWordings.map(List<String>.from).toList(),
      explanation: explanation,
      code: code,
      language: language,
      questionType: questionType,
      rating: rating,
      ratingReasons: List.from(ratingReasons),
      ratingNote: ratingNote,
      isNew: isNew,
      isReplaced: isReplaced,
    );
  }

  /// Builds a question from the API format (0-based answers), as in a dry run or Generation Draft.
  factory DraftQuestion.fromJson(Map<String, dynamic> json) {
    return DraftQuestion.fromQuestion(
      Question.fromJson({...json, 'id': json['id'] ?? 0}),
    );
  }

  factory DraftQuestion.fromQuestion(Question q) {
    // Convert 0-based API indices to 1-based draft indices
    final answers = q.correctAnswers?.map((a) => a + 1).toList() ?? [];

    return DraftQuestion(
      question: q.question,
      alternativeQuestions: q.alternativeQuestions,
      options: List<String>.from(q.options),
      extraWrongAnswers: q.extraWrongAnswers,
      correctAnswers: answers,
      optionWordings: q.optionWordings ?? [],
      explanation: q.explanation ?? '',
      code: q.code ?? '',
      language: q.language ?? '',
      questionType: q.questionType,
      rating: q.rating,
      ratingReasons: List.from(q.ratingReasons),
      ratingNote: q.ratingNote,
    );
  }
}

class DraftQuiz {
  int? id;
  String title;
  String description;
  String type;
  int maxOptions;
  List<DraftQuestion> questions;

  /// Collection for a new quiz (create only).
  int? collectionId;

  /// The new-quiz Generation this Draft came from (create only).
  int? generationId;

  DraftQuiz({
    this.id,
    this.title = '',
    this.description = '',
    this.type = 'practice',
    this.maxOptions = 4,
    this.collectionId,
    this.generationId,
    List<DraftQuestion>? questions,
  }) : questions = questions ?? [];

  /// A Draft in create mode from a dry-run or Generation response.
  factory DraftQuiz.fromDraftJson(Map<String, dynamic> json) {
    return DraftQuiz(
      title: (json['title'] ?? '').toString(),
      description: (json['description'] ?? '').toString(),
      type: (json['type'] ?? 'practice').toString(),
      maxOptions: (json['max_options'] as int?) ?? 4,
      questions: _questionsFromJson(json['questions']),
    );
  }

  static List<DraftQuestion> _questionsFromJson(Object? questions) {
    return ((questions as List?) ?? const [])
        .map((q) => DraftQuestion.fromJson(q as Map<String, dynamic>))
        .toList();
  }

  bool get isEditMode => id != null;

  void loadFromQuiz(Quiz q) {
    id = q.id;
    title = q.title;
    description = q.description;
    type = q.type;
    maxOptions = q.maxOptions;
    questions = q.questions.map(DraftQuestion.fromQuestion).toList();
  }

  /// Uses a new-quiz Generation's questions as the Draft's questions.
  void setGeneratedQuestions(List<dynamic> generated) {
    questions = _questionsFromJson(generated);
  }

  /// Appends "generate more" questions, marked new until saved.
  void mergeGeneratedQuestions(List<dynamic> generated) {
    questions.addAll(_questionsFromJson(generated).map((q) => q..isNew = true));
  }

  /// Replaces a question with its regenerated version, marked replaced until saved.
  void replaceQuestion(int index, Map<String, dynamic> generated) {
    if (index < 0 || index >= questions.length) return;
    final replacement = DraftQuestion.fromJson(generated)
      ..isReplaced = true
      ..isNew = questions[index].isNew
      ..setRating(null);
    questions[index] = replacement;
  }

  /// Stores an edited question; its Rating is cleared if the content changed.
  void updateQuestion(int index, DraftQuestion edited) {
    if (index < 0 || index >= questions.length) return;
    if (!edited.sameContentAs(questions[index])) {
      edited.setRating(null);
    }
    questions[index] = edited;
  }

  /// The `POST /generations` body for "generate more" from this Draft's current questions.
  Map<String, dynamic> generateMoreRequest({
    required String studyNotes,
    required int count,
    String focus = '',
  }) {
    return {
      'kind': GenerationKind.more,
      ..._followUpBase(studyNotes),
      'question_count': count,
      if (focus.isNotEmpty) 'focus': focus,
    };
  }

  /// The `POST /generations` body for regenerating the question at [index].
  Map<String, dynamic> regenerateRequest(
    int index, {
    required String studyNotes,
    String reason = '',
  }) {
    final question = questions[index];
    final content = question.isValid
        ? question.toJson()
        : {
            'question': question.question,
            'options': question.options
                .where((o) => o.trim().isNotEmpty)
                .toList(),
            'correct_answers': <int>[],
          };
    return {
      'kind': GenerationKind.regenerate,
      ..._followUpBase(studyNotes),
      'question': content,
      if (reason.isNotEmpty) 'reason': reason,
    };
  }

  /// Unfinished questions are left out: the server refuses them. The quiz or collection
  /// tells the server which Ratings come from other quizzes.
  Map<String, dynamic> _followUpBase(String studyNotes) => {
    'study_notes': studyNotes,
    'max_options': maxOptions,
    if (id != null) 'quiz_id': id,
    if (id == null && collectionId != null) 'collection_id': collectionId,
    'questions': questions
        .where((q) => q.isValid)
        .map((q) => q.toJson())
        .toList(),
  };

  bool get isValid {
    if (title.trim().isEmpty) return false;
    if (questions.isEmpty) return false;
    return questions.every((q) => q.isValid);
  }

  int get validQuestionCount => questions.where((q) => q.isValid).length;

  int get needsFixingCount => questions.where((q) => q.needsFixing).length;

  void addQuestion() {
    questions.add(DraftQuestion());
  }

  void removeQuestion(int index) {
    if (index >= 0 && index < questions.length) {
      questions.removeAt(index);
    }
  }

  void moveQuestionUp(int index) {
    if (index > 0 && index < questions.length) {
      final q = questions.removeAt(index);
      questions.insert(index - 1, q);
    }
  }

  void moveQuestionDown(int index) {
    if (index >= 0 && index < questions.length - 1) {
      final q = questions.removeAt(index);
      questions.insert(index + 1, q);
    }
  }

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{
      'title': title,
      'type': type,
      'questions': questions.map((q) => q.toJson()).toList(),
    };

    if (description.trim().isNotEmpty) {
      json['description'] = description;
    }

    if (maxOptions > 0) {
      json['max_options'] = maxOptions;
    }

    if (!isEditMode) {
      if (collectionId != null) json['collection_id'] = collectionId;
      if (generationId != null) json['generation_id'] = generationId;
    }

    return json;
  }

  void clear() {
    id = null;
    title = '';
    description = '';
    type = 'practice';
    maxOptions = 4;
    collectionId = null;
    generationId = null;
    questions.clear();
  }
}
