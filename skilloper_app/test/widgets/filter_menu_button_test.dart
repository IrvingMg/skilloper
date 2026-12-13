import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/widgets/search_filter_bar.dart';

void main() {
  Future<void> pumpMenu(
    WidgetTester tester, {
    required String mode,
    required String lastScore,
    ValueChanged<String>? onMode,
    ValueChanged<String>? onLastScore,
  }) {
    return tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Center(
            child: FilterMenuButton(
              sections: [
                FilterSection(
                  title: 'Mode',
                  options: kQuizTypeFilterOptions,
                  selected: mode,
                  onChanged: onMode ?? (_) {},
                ),
                FilterSection(
                  title: 'Last score',
                  options: kLastScoreFilterOptions,
                  selected: lastScore,
                  onChanged: onLastScore ?? (_) {},
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  testWidgets('the menu lists Mode and Last score sections', (tester) async {
    await pumpMenu(tester, mode: '', lastScore: '');
    expect(find.text('All'), findsOneWidget);

    await tester.tap(find.byType(FilterMenuButton));
    await tester.pumpAndSettle();

    for (final label in [
      'Mode',
      'Practice',
      'Exam',
      'Last score',
      'Not tried',
      'Low',
      'under 60%',
      'Medium',
      '60–79%',
      'High',
      '80% and up',
    ]) {
      expect(find.text(label), findsOneWidget, reason: label);
    }
  });

  testWidgets('choosing a Last score keeps the Mode filter', (tester) async {
    final modes = <String>[];
    final lastScores = <String>[];
    await pumpMenu(
      tester,
      mode: 'exam',
      lastScore: '',
      onMode: modes.add,
      onLastScore: lastScores.add,
    );

    await tester.tap(find.byType(FilterMenuButton));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Low'));
    await tester.pumpAndSettle();

    expect(lastScores, ['low']);
    expect(modes, isEmpty);
  });

  testWidgets('the button names every active filter', (tester) async {
    await pumpMenu(tester, mode: 'exam', lastScore: 'not_tried');

    expect(find.text('Exam, Not tried'), findsOneWidget);
  });
}
