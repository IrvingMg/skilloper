import 'package:flutter_test/flutter_test.dart';
import 'package:skilloper_app/models/generation.dart';

void main() {
  test('limited quota allows counts up to what is left', () {
    final quota = GenerationQuota.fromJson({
      'unlimited': false,
      'limit': 100,
      'used': 96,
      'remaining': 4,
      'next_available_at': '2026-12-11T09:00:00Z',
    });
    expect(quota.allows(4), isTrue);
    expect(quota.allows(5), isFalse);
    expect(quota.nextAvailableAt, DateTime.utc(2026, 12, 11, 9));
  });

  test('unlimited quota allows any count', () {
    final quota = GenerationQuota.fromJson({'unlimited': true});
    expect(quota.allows(1000), isTrue);
    expect(quota.nextAvailableAt, isNull);
  });
}
