import 'package:flutter_test/flutter_test.dart';
import 'package:skilloper_app/models/draft_quiz.dart';
import 'package:skilloper_app/models/quiz.dart';

Map<String, dynamic> serverQuestion(
  String text, {
  List<int> answers = const [1],
}) => {
  'question_type': answers.length > 1 ? 'multiple_choice' : 'single_choice',
  'question': text,
  'options': ['Alpha', 'Beta', 'Gamma'],
  'correct_answers': answers,
  'explanation': 'Because.',
  'alternative_questions': ['Rephrased $text'],
  'rating': null,
  'rating_reasons': <String>[],
  'rating_note': null,
};

Map<String, dynamic> draftResponse() => {
  'title': 'Networking',
  'description': 'Layers',
  'type': 'exam',
  'max_options': 5,
  'questions': [
    serverQuestion('First?'),
    serverQuestion('Second?', answers: [0, 2]),
  ],
};

void main() {
  group('Draft from a dry run or Generation', () {
    test('loads in create mode with 1-based answers', () {
      final draft = DraftQuiz.fromDraftJson(draftResponse());

      expect(draft.isEditMode, isFalse);
      expect(draft.title, 'Networking');
      expect(draft.description, 'Layers');
      expect(draft.type, 'exam');
      expect(draft.maxOptions, 5);
      expect(draft.questions, hasLength(2));
      expect(draft.questions[0].correctAnswers, [2]);
      expect(draft.questions[1].correctAnswers, [1, 3]);
      expect(draft.questions[1].isMultipleChoice, isTrue);
      expect(draft.questions[0].alternativeQuestions, ['Rephrased First?']);
      expect(draft.isValid, isTrue);
    });

    test('round-trips to the API format', () {
      final draft = DraftQuiz.fromDraftJson(draftResponse());
      final json = draft.toJson();
      final questions = json['questions'] as List;
      expect((questions[0] as Map)['correct_answers'], [1]);
      expect((questions[1] as Map)['correct_answers'], [0, 2]);
      expect(json.containsKey('generation_id'), isFalse);
    });

    test(
      'generated questions replace the Draft questions but keep Details',
      () {
        final draft = DraftQuiz(title: 'Mine', type: 'practice', maxOptions: 4)
          ..generationId = 12;
        draft.setGeneratedQuestions([serverQuestion('Generated?')]);

        expect(draft.title, 'Mine');
        expect(draft.questions.single.question, 'Generated?');
        expect(draft.toJson()['generation_id'], 12);
      },
    );

    test('collection id is sent on create', () {
      final draft = DraftQuiz.fromDraftJson(draftResponse())..collectionId = 3;
      expect(draft.toJson()['collection_id'], 3);
    });
  });

  group('Generate more and regenerate', () {
    DraftQuiz savedQuiz() {
      final quiz = Quiz.fromJson({
        'id': 7,
        'title': 'Saved',
        'description': '',
        'type': 'practice',
        'max_options': 4,
        'created_at': '2026-01-01T00:00:00Z',
        'questions': [
          {...serverQuestion('Liked?'), 'id': 1, 'rating': 'up'},
          {
            ...serverQuestion('Weak?'),
            'id': 2,
            'rating': 'down',
            'rating_reasons': ['unclear_question', 'weak_explanation'],
            'rating_note': 'says nothing new',
          },
        ],
      });
      return DraftQuiz()..loadFromQuiz(quiz);
    }

    test('loading a saved quiz keeps Ratings', () {
      final draft = savedQuiz();
      expect(draft.questions[0].rating, 'up');
      expect(draft.questions[1].rating, 'down');
      expect(draft.questions[1].ratingReasons, [
        'unclear_question',
        'weak_explanation',
      ]);
      expect(draft.questions[1].ratingNote, 'says nothing new');
    });

    test('counts the questions rated down as needing a fix', () {
      final draft = savedQuiz();
      expect(draft.needsFixingCount, 1);
      draft.updateQuestion(1, draft.questions[1].copy()..question = 'Fixed?');
      expect(draft.needsFixingCount, 0);
    });

    test('a thumbs down describes its reasons and note', () {
      final draft = savedQuiz();
      expect(
        draft.questions[1].ratingDescription,
        'Unclear question, Weak explanation: says nothing new',
      );
      expect(draft.questions[0].ratingDescription, '');
      final noteOnly = draft.questions[1].copy()..ratingReasons = [];
      expect(noteOnly.ratingDescription, 'says nothing new');
    });

    test('merged questions are appended and marked new', () {
      final draft = savedQuiz();
      draft.mergeGeneratedQuestions([
        serverQuestion('More one?'),
        serverQuestion('More two?'),
      ]);

      expect(draft.questions, hasLength(4));
      expect(draft.questions[2].question, 'More one?');
      expect(draft.questions[2].isNew, isTrue);
      expect(draft.questions[3].isNew, isTrue);
      expect(draft.questions[0].isNew, isFalse);
    });

    test('a replaced question is marked and loses its Rating', () {
      final draft = savedQuiz();
      draft.replaceQuestion(1, serverQuestion('Better?'));

      final replaced = draft.questions[1];
      expect(replaced.question, 'Better?');
      expect(replaced.isReplaced, isTrue);
      expect(replaced.rating, isNull);
      expect(replaced.ratingReasons, isEmpty);
      expect(replaced.ratingNote, isNull);
      final json = draft.toJson()['questions'] as List;
      expect((json[1] as Map).containsKey('rating'), isFalse);
    });

    test('Ratings are kept through toJson', () {
      final json = savedQuiz().toJson()['questions'] as List;
      expect((json[0] as Map)['rating'], 'up');
      expect((json[0] as Map).containsKey('rating_reasons'), isFalse);
      expect((json[0] as Map).containsKey('rating_note'), isFalse);
      expect((json[1] as Map)['rating'], 'down');
      expect((json[1] as Map)['rating_reasons'], [
        'unclear_question',
        'weak_explanation',
      ]);
      expect((json[1] as Map)['rating_note'], 'says nothing new');
    });

    test('editing a question clears its Rating', () {
      final draft = savedQuiz();
      final edited = draft.questions[1].copy()..question = 'Clearer?';
      draft.updateQuestion(1, edited);

      expect(draft.questions[1].question, 'Clearer?');
      expect(draft.questions[1].rating, isNull);
      expect(draft.questions[1].ratingReasons, isEmpty);
      expect(draft.questions[1].ratingNote, isNull);
    });

    test('saving an unchanged question keeps its Rating', () {
      final draft = savedQuiz();
      draft.updateQuestion(0, draft.questions[0].copy());
      expect(draft.questions[0].rating, 'up');
    });

    List<Map<String, dynamic>> sentQuestions(Map<String, dynamic> body) =>
        (body['questions'] as List).cast<Map<String, dynamic>>();

    test('generate more sends the notes and the current questions', () {
      final draft = savedQuiz();
      draft.updateQuestion(
        1,
        draft.questions[1].copy()..question = 'Edited, not saved?',
      );
      draft.addQuestion();

      final body = draft.generateMoreRequest(
        studyNotes: 'My notes',
        count: 3,
        focus: 'TCP',
      );

      expect(body['kind'], 'more');
      expect(body['study_notes'], 'My notes');
      expect(body['question_count'], 3);
      expect(body['focus'], 'TCP');
      expect(body['max_options'], 4);
      expect(body['quiz_id'], 7);
      final questions = sentQuestions(body);
      expect(questions.map((q) => q['question']), [
        'Liked?',
        'Edited, not saved?',
      ], reason: 'the blank question being written is left out');
      expect(questions[0]['rating'], 'up');
      expect(questions[1].containsKey('rating'), isFalse);
      expect(questions[1]['correct_answers'], [1]);
    });

    test('generate more works on a Draft with no questions or focus', () {
      final body = DraftQuiz().generateMoreRequest(
        studyNotes: 'My notes',
        count: 1,
      );
      expect(body['questions'], isEmpty);
      expect(body.containsKey('focus'), isFalse);
    });

    test('regenerate sends the question, the notes and the Draft', () {
      final draft = DraftQuiz.fromDraftJson(draftResponse());
      draft.questions[0].rating = 'up';

      final body = draft.regenerateRequest(
        1,
        studyNotes: 'My notes',
        reason: 'too easy',
      );

      expect(body['kind'], 'regenerate');
      expect(body['study_notes'], 'My notes');
      expect(body['reason'], 'too easy');
      expect(body['max_options'], 5);
      expect((body['question'] as Map)['question'], 'Second?');
      expect((body['question'] as Map)['correct_answers'], [0, 2]);
      expect(sentQuestions(body).map((q) => q['question']), [
        'First?',
        'Second?',
      ]);
      expect(sentQuestions(body)[0]['rating'], 'up');
      expect(body.containsKey('quiz_id'), isFalse);
    });

    test('a new Draft names its collection to generations', () {
      final draft = DraftQuiz.fromDraftJson(draftResponse())..collectionId = 3;
      expect(draft.regenerateRequest(0, studyNotes: 'n')['collection_id'], 3);
      expect(
        draft.generateMoreRequest(studyNotes: 'n', count: 1)['collection_id'],
        3,
      );
    });

    test('an unfinished question can still be regenerated', () {
      final draft = DraftQuiz()..addQuestion();
      draft.questions[0]
        ..question = 'Half written?'
        ..options = ['One', ''];

      final body = draft.regenerateRequest(0, studyNotes: 'My notes');

      expect(body['question'], {
        'question': 'Half written?',
        'options': ['One'],
        'correct_answers': <int>[],
      });
      expect(body['questions'], isEmpty);
      expect(body.containsKey('reason'), isFalse);
    });
  });
}
