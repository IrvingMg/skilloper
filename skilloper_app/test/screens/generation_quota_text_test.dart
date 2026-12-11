import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/generation.dart';
import 'package:skilloper_app/screens/create_quiz/generation_quota_text.dart';
import 'package:skilloper_app/theme/app_colors.dart';

void main() {
  Future<void> pumpQuota(
    WidgetTester tester,
    GenerationQuota? quota,
    int requested,
  ) {
    return tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: GenerationQuotaText(quota: quota, requested: requested),
        ),
      ),
    );
  }

  Color badgeColor(WidgetTester tester) {
    final badge = tester.widget<Container>(
      find.byKey(const ValueKey('quota-badge')),
    );
    return (badge.decoration! as BoxDecoration).color!;
  }

  testWidgets('shows what is left as a neutral badge', (tester) async {
    await pumpQuota(
      tester,
      const GenerationQuota(unlimited: false, limit: 100, remaining: 38),
      10,
    );

    expect(find.text('38 of 100 left today'), findsOneWidget);
    expect(badgeColor(tester), AppColors.primaryContainer);
    expect(find.textContaining('Lower the number'), findsNothing);
  });

  testWidgets('warns when the request is over what is left', (tester) async {
    await pumpQuota(
      tester,
      const GenerationQuota(unlimited: false, limit: 100, remaining: 5),
      10,
    );

    expect(find.text('5 of 100 left today'), findsOneWidget);
    expect(badgeColor(tester), AppColors.warningContainer);
    expect(find.textContaining('Lower the number'), findsOneWidget);
  });

  testWidgets('says when more become available once none are left', (
    tester,
  ) async {
    await pumpQuota(
      tester,
      GenerationQuota(
        unlimited: false,
        limit: 100,
        nextAvailableAt: DateTime.now().add(const Duration(hours: 3)),
      ),
      1,
    );

    expect(find.text('0 of 100 left today'), findsOneWidget);
    expect(badgeColor(tester), AppColors.error.withValues(alpha: 0.15));
    expect(find.textContaining('More become available'), findsOneWidget);
  });

  testWidgets('shows nothing without a limit', (tester) async {
    await pumpQuota(tester, const GenerationQuota(unlimited: true), 10);
    expect(find.byKey(const ValueKey('quota-badge')), findsNothing);
  });
}
