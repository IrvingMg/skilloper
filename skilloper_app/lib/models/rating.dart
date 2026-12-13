/// A quick reason a thumbs down can carry.
class RatingReason {
  final String code;
  final String label;
  final String? help;

  const RatingReason(this.code, this.label, [this.help]);

  static const all = [
    RatingReason(
      'wrong_answer',
      'Wrong answer',
      'the marked answer is incorrect',
    ),
    RatingReason('unclear_question', 'Unclear question', 'hard to understand'),
    RatingReason(
      'weak_explanation',
      'Weak explanation',
      'unclear, not useful or just repeats the answer',
    ),
    RatingReason('too_easy', 'Too easy'),
    RatingReason('too_hard', 'Too hard'),
    RatingReason(
      'off_topic',
      'Off-topic',
      "not in my notes or not what I'm studying",
    ),
    RatingReason(
      'guessable',
      'Guessable',
      'the answer is obvious from the options',
    ),
    RatingReason('duplicate', 'Duplicate', 'too close to another question'),
  ];

  static String labelOf(String code) =>
      all.where((r) => r.code == code).firstOrNull?.label ?? code;
}

/// What a thumbs down says: quick reason codes and an optional note.
class ThumbsDownDetails {
  final List<String> reasons;
  final String? note;

  const ThumbsDownDetails({this.reasons = const [], this.note});

  /// "Unclear question, Weak explanation: note", as a regenerate reason.
  String describe() {
    final labels = reasons.map(RatingReason.labelOf).join(', ');
    final trimmedNote = note?.trim() ?? '';
    if (labels.isEmpty) return trimmedNote;
    if (trimmedNote.isEmpty) return labels;
    return '$labels: $trimmedNote';
  }
}

List<String> parseRatingReasons(Object? json) =>
    json is List ? json.map((e) => e.toString()).toList() : <String>[];
