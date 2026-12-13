import 'registration_mode.dart';

/// The choices an Admin changes while the server runs; the server checks every range.
class ServerSettings {
  final String provider;
  final String model;
  final int dailyQuestionQuota;
  final int maxGenerationQuestions;
  final int maxStudyNotesKb;
  final RegistrationMode registrationMode;
  final int inviteExpiryHours;

  /// False while the server has no Provider API key, so no one can generate.
  final bool generationAvailable;

  const ServerSettings({
    required this.provider,
    required this.model,
    required this.dailyQuestionQuota,
    required this.maxGenerationQuestions,
    required this.maxStudyNotesKb,
    required this.registrationMode,
    required this.inviteExpiryHours,
    required this.generationAvailable,
  });

  factory ServerSettings.fromJson(Map<String, dynamic> json) {
    return ServerSettings(
      provider: json['provider'] as String? ?? '',
      model: json['model'] as String? ?? '',
      dailyQuestionQuota: json['daily_question_quota'] as int,
      maxGenerationQuestions: json['max_generation_questions'] as int,
      maxStudyNotesKb: json['max_study_notes_kb'] as int,
      registrationMode: RegistrationMode.fromJson(json['registration_mode']),
      inviteExpiryHours: json['invite_expiry_hours'] as int,
      generationAvailable: json['generation_available'] as bool,
    );
  }
}

/// A whole-number setting and its allowed range, as the server checks it.
class SettingRange {
  final int min;
  final int max;

  const SettingRange(this.min, this.max);

  bool contains(int value) => value >= min && value <= max;

  static const dailyQuestionQuota = SettingRange(0, 10000);
  static const maxGenerationQuestions = SettingRange(1, 100);
  static const maxStudyNotesKb = SettingRange(1, 500);
  static const inviteExpiryHours = SettingRange(1, 720);
}
