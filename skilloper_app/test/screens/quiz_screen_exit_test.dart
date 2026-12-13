import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/quiz.dart';
import 'package:skilloper_app/screens/quiz_screen.dart';

void main() {
  testWidgets('leaving a practice quiz early abandons its Attempt', (
    tester,
  ) async {
    final requests = <http.Request>[];
    final client = MockClient((request) async {
      requests.add(request);
      return http.Response(
        json.encode({
          'id': 7,
          'quiz_id': 1,
          'status': 'abandoned',
          'created_at': '2026-01-01T00:00:00Z',
          'answers': <Object>[],
        }),
        200,
      );
    });
    final quiz = Quiz.fromJson({
      'id': 1,
      'title': 'Go',
      'type': 'practice',
      'created_at': '2026-01-01T00:00:00Z',
      'questions': [
        {
          'id': 1,
          'question': 'One?',
          'options': ['a', 'b'],
        },
      ],
    });

    await http.runWithClient(() async {
      await tester.pumpWidget(
        MaterialApp(home: QuizScreen(quiz: quiz, attemptId: 7)),
      );
      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Leave'));
      await tester.pumpAndSettle();
    }, () => client);

    final abandon = requests.singleWhere(
      (request) => request.method == 'PATCH',
    );
    expect(abandon.url.path, endsWith('/attempts/7'));
    expect(json.decode(abandon.body), {'status': 'completed'});
  });
}
