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
