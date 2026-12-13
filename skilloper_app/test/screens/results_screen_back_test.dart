import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/attempt.dart';
import 'package:skilloper_app/models/quiz.dart';
import 'package:skilloper_app/screens/results_screen.dart';

void main() {
  testWidgets('back waits until the Attempt is submitted', (tester) async {
    final response = Completer<http.Response>();
    final client = MockClient((_) => response.future);
    final quiz = Quiz.fromJson({
      'id': 1,
      'title': 'Go',
      'type': 'exam',
      'created_at': '2026-01-01T00:00:00Z',
      'questions': <Object>[],
    });

    await http.runWithClient(() async {
      await tester.pumpWidget(
        MaterialApp(
          home: Builder(
            builder: (context) => TextButton(
              onPressed: () => Navigator.push(
                context,
                MaterialPageRoute<void>(
                  builder: (_) => ResultsScreen(
                    quiz: quiz,
                    userAnswers: const <UserAnswerRequest>[],
                    attemptId: 7,
                  ),
                ),
              ),
              child: const Text('Home'),
            ),
          ),
        ),
      );
      await tester.tap(find.text('Home'));
      for (var i = 0; i < 5; i++) {
        await tester.pump(const Duration(milliseconds: 100));
      }

      await tester.binding.handlePopRoute();
      for (var i = 0; i < 10; i++) {
        await tester.pump(const Duration(milliseconds: 100));
      }
      expect(find.byType(ResultsScreen), findsOneWidget);

      response.complete(http.Response('{"error": "boom"}', 500));
      await tester.pump();
      await tester.pump();

      await tester.binding.handlePopRoute();
      await tester.pumpAndSettle();
      expect(find.byType(ResultsScreen), findsNothing);
    }, () => client);
  });
}
