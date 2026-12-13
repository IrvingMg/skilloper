import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/quiz.dart';
import 'package:skilloper_app/widgets/quiz_list_item.dart';

QuizSummary quizWith(List<int> scores) => QuizSummary.fromJson({
  'id': 1,
  'title': 'A rather long quiz title about Go concurrency patterns',
  'type': 'practice',
  'created_at': DateTime(2020, 1, 1, 12).toUtc().toIso8601String(),
  'question_count': 10,
  'collection_id': 3,
  'collection_name': 'Backend',
  'recent_scores': scores,
  'last_played_at': scores.isEmpty
      ? null
      : DateTime(2020, 1, 2, 12).toUtc().toIso8601String(),
});

Future<void> pumpItem(
  WidgetTester tester,
  QuizSummary quiz, {
  double width = 600,
  VoidCallback? onTap,
  VoidCallback? onHistoryTap,
  bool showPlayedDate = false,
}) async {
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: Center(
          child: SizedBox(
            width: width,
            child: QuizListItem(
              quiz: quiz,
              onTap: onTap ?? () {},
              onHistoryTap: onHistoryTap ?? () {},
              onEdit: () {},
              onDelete: () {},
              onMoveToCollection: () {},
              showPlayedDate: showPlayedDate,
            ),
          ),
        ),
      ),
    ),
  );
}

void main() {
  testWidgets('a quiz never finished says Not tried yet', (tester) async {
    await pumpItem(tester, quizWith([]));

    expect(find.text('Not tried yet'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('Recent scores')), findsNothing);
  });

  testWidgets('one completed Attempt shows one bar and its score', (
    tester,
  ) async {
    await pumpItem(tester, quizWith([72]));

    expect(find.text('72%'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp(r'Recent scores: 72%\.')), findsOne);
    expect(find.text('Not tried yet'), findsNothing);
  });

  testWidgets('five Attempts show oldest to newest with the latest score', (
    tester,
  ) async {
    await pumpItem(tester, quizWith([20, 45, 60, 79, 85]));

    expect(find.text('85%'), findsOneWidget);
    expect(
      find.bySemanticsLabel(
        RegExp(r'Recent scores: 20%, 45%, 60%, 79%, 85%\.'),
      ),
      findsOne,
    );
  });

  testWidgets('shows when the quiz was added by default', (tester) async {
    await pumpItem(tester, quizWith([72]));

    expect(find.text('Added Jan 1'), findsOneWidget);
    expect(find.textContaining('Played'), findsNothing);
  });

  testWidgets('shows when the quiz was last played in a played sort', (
    tester,
  ) async {
    await pumpItem(tester, quizWith([72]), showPlayedDate: true);

    expect(find.text('Played Jan 2'), findsOneWidget);
    expect(find.textContaining('Added'), findsNothing);
  });

  testWidgets(
    'a quiz never finished shows when it was added in a played sort',
    (tester) async {
      await pumpItem(tester, quizWith([]), showPlayedDate: true);

      expect(find.text('Added Jan 1'), findsOneWidget);
    },
  );

  testWidgets('fits a narrow screen', (tester) async {
    await pumpItem(
      tester,
      quizWith([20, 45, 60, 79, 100]),
      width: 320,
      showPlayedDate: true,
    );
    expect(tester.takeException(), isNull);
    expect(find.text('100%'), findsOneWidget);
    expect(find.text('Played Jan 2'), findsOneWidget);

    await pumpItem(tester, quizWith([]), width: 320);
    expect(tester.takeException(), isNull);
    expect(find.text('Not tried yet'), findsOneWidget);
  });

  testWidgets('tapping the bars opens history, elsewhere starts the quiz', (
    tester,
  ) async {
    var started = 0;
    var history = 0;
    await pumpItem(
      tester,
      quizWith([50, 90]),
      onTap: () => started++,
      onHistoryTap: () => history++,
    );

    await tester.tap(find.text('90%'));
    expect(history, 1);
    expect(started, 0);

    await tester.tap(find.textContaining('Go concurrency'));
    expect(started, 1);
    expect(history, 1);
  });
}
