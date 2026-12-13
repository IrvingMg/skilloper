import 'package:flutter_test/flutter_test.dart';
import 'package:skilloper_app/models/admin_user.dart';
import 'package:skilloper_app/models/plan.dart';
import 'package:skilloper_app/services/auth_service.dart';

void main() {
  Map<String, dynamic> userJson(Object? plan) => {
    'id': 2,
    'username': 'alice_user',
    'is_admin': false,
    'created_at': '2026-12-10T10:00:00Z',
    'max_generation_questions': 30,
    'max_study_notes_kb': 100,
    'plan': ?plan,
  };

  test('reads the Plan from the user JSON', () {
    expect(User.fromJson(userJson('premium')).plan, Plan.premium);
    expect(User.fromJson(userJson('premium')).isPremium, isTrue);
    expect(User.fromJson(userJson('free')).isPremium, isFalse);
    expect(AdminUser.fromJson(userJson('premium')).plan, Plan.premium);
  });

  test('treats a missing or unknown Plan as Free', () {
    expect(User.fromJson(userJson(null)).plan, Plan.free);
    expect(AdminUser.fromJson(userJson('gold')).plan, Plan.free);
  });

  test('may generate only when the server names a Provider', () {
    final on = {...userJson('premium'), 'generation_provider': 'Anthropic'};
    expect(User.fromJson(on).generationAvailable, isTrue);
    expect(
      User.fromJson(userJson('premium')).generationAvailable,
      isFalse,
      reason: 'generation is off on the server',
    );
    expect(User.fromJson(userJson('free')).generationAvailable, isFalse);
  });

  test('says why generation is blocked', () {
    final on = {...userJson('premium'), 'generation_provider': 'Anthropic'};
    expect(User.fromJson(on).generationBlockedNote, isNull);
    expect(
      User.fromJson(userJson('premium')).generationBlockedNote,
      'Not available right now',
    );
    expect(
      User.fromJson(userJson('free')).generationBlockedNote,
      'Premium feature',
    );
  });
}
