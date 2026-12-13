class GenerationKind {
  static const String newQuiz = 'new';
  static const String more = 'more';
  static const String regenerate = 'regenerate';
}

class GenerationStatus {
  GenerationStatus._();

  static const String pending = 'pending';
  static const String completed = 'completed';
  static const String failed = 'failed';
}

/// One request to the LLM to produce Questions from Study Notes.
class Generation {
  final int id;
  final String kind;
  final String status;
  final String? error;
  final Map<String, dynamic>? draft;
  final int questionCount;
  final int droppedCount;
  final bool imagesStripped;
  final DateTime createdAt;

  const Generation({
    required this.id,
    required this.kind,
    required this.status,
    required this.createdAt,
    this.error,
    this.draft,
    this.questionCount = 0,
    this.droppedCount = 0,
    this.imagesStripped = false,
  });

  factory Generation.fromJson(Map<String, dynamic> json) {
    return Generation(
      id: json['id'] as int,
      kind: (json['kind'] ?? '').toString(),
      status: (json['status'] ?? GenerationStatus.pending).toString(),
      error: json['error'] as String?,
      draft: json['draft'] as Map<String, dynamic>?,
      questionCount: json['question_count'] as int? ?? 0,
      droppedCount: json['dropped_count'] as int? ?? 0,
      imagesStripped: json['images_stripped'] as bool? ?? false,
      createdAt: DateTime.parse(json['created_at'] as String),
    );
  }

  bool get isPending => status == GenerationStatus.pending;
  bool get isCompleted => status == GenerationStatus.completed;

  List<dynamic> get draftQuestions =>
      (draft?['questions'] as List<dynamic>?) ?? const [];
}

/// The user's daily question quota for Generations; admins are unlimited.
class GenerationQuota {
  final bool unlimited;
  final int limit;
  final int remaining;

  /// When the oldest counted Generation leaves the 24-hour window.
  final DateTime? nextAvailableAt;

  const GenerationQuota({
    required this.unlimited,
    this.limit = 0,
    this.remaining = 0,
    this.nextAvailableAt,
  });

  factory GenerationQuota.fromJson(Map<String, dynamic> json) {
    final next = json['next_available_at'] as String?;
    return GenerationQuota(
      unlimited: json['unlimited'] as bool? ?? false,
      limit: json['limit'] as int? ?? 0,
      remaining: json['remaining'] as int? ?? 0,
      nextAvailableAt: next == null ? null : DateTime.parse(next),
    );
  }

  bool allows(int count) => unlimited || count <= remaining;
}

/// The user's own instructions for every Generation and whether their Ratings shape it.
class GenerationPreferences {
  final String instructions;
  final bool learnFromRatings;

  /// What the user's Ratings add to the prompt.
  final String preview;

  const GenerationPreferences({
    this.instructions = '',
    this.learnFromRatings = true,
    this.preview = '',
  });

  factory GenerationPreferences.fromJson(Map<String, dynamic> json) =>
      GenerationPreferences(
        instructions: (json['instructions'] ?? '').toString(),
        learnFromRatings: json['learn_from_ratings'] as bool? ?? true,
        preview: (json['preview'] ?? '').toString(),
      );
}
