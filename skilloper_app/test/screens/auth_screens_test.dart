import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/registration_mode.dart';
import 'package:skilloper_app/screens/login_screen.dart';
import 'package:skilloper_app/screens/register_screen.dart';

const _validPassword = 'a long enough password';

final _session = {
  'token': 't',
  'refresh_token': 'r',
  'user': {
    'id': 1,
    'username': 'someone',
    'is_admin': false,
    'plan': 'free',
    'generation_provider': 'Anthropic',
    'max_generation_questions': 30,
    'max_study_notes_kb': 100,
    'created_at': '2026-01-01T00:00:00Z',
  },
};

/// Fakes the server and returns the POST requests sent.
Future<List<http.Request>> _withServer(Future<void> Function() body) async {
  FlutterSecureStorage.setMockInitialValues({});
  final posts = <http.Request>[];
  await http.runWithClient(body, () {
    return MockClient((request) async {
      if (request.method != 'POST') {
        return http.Response(json.encode({'mode': 'open'}), 200);
      }
      posts.add(request);
      return http.Response(json.encode(_session), 201);
    });
  });
  return posts;
}

Finder _field(String label) => find.widgetWithText(TextFormField, label);

Future<void> _showLogin(WidgetTester tester, VoidCallback onSuccess) async {
  await tester.pumpWidget(
    MaterialApp(home: LoginScreen(onLoginSuccess: onSuccess)),
  );
  await tester.pumpAndSettle();
}

Future<void> _showRegister(WidgetTester tester, VoidCallback onSuccess) async {
  await tester.pumpWidget(
    MaterialApp(
      home: RegisterScreen(
        onRegisterSuccess: onSuccess,
        registrationMode: RegistrationMode.open,
      ),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  group('Sign in', () {
    testWidgets('an empty username is refused', (tester) async {
      final posts = await _withServer(() async {
        await _showLogin(tester, () {});
        await tester.enterText(_field('Password'), 'my password');
        await tester.tap(find.widgetWithText(FilledButton, 'Sign In'));
        await tester.pumpAndSettle();
      });
      expect(find.text('Please enter your username'), findsOneWidget);
      expect(posts, isEmpty);
    });

    testWidgets('an empty password is refused', (tester) async {
      final posts = await _withServer(() async {
        await _showLogin(tester, () {});
        await tester.enterText(_field('Username'), 'someone');
        await tester.tap(find.widgetWithText(FilledButton, 'Sign In'));
        await tester.pumpAndSettle();
      });
      expect(find.text('Please enter your password'), findsOneWidget);
      expect(posts, isEmpty);
    });

    testWidgets('Enter on the password signs in', (tester) async {
      var signedIn = false;
      final posts = await _withServer(() async {
        await _showLogin(tester, () => signedIn = true);
        await tester.enterText(_field('Username'), 'someone');
        await tester.enterText(_field('Password'), 'my password');
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
      });
      expect(posts, hasLength(1));
      expect(posts.single.url.path, endsWith('/sessions'));
      expect(json.decode(posts.single.body), {
        'username': 'someone',
        'password': 'my password',
      });
      expect(signedIn, isTrue);
    });
  });

  group('Sign up', () {
    Future<List<http.Request>> submit(
      WidgetTester tester, {
      String password = _validPassword,
      String confirm = _validPassword,
      VoidCallback? onSuccess,
    }) => _withServer(() async {
      await _showRegister(tester, onSuccess ?? () {});
      await tester.enterText(_field('Username'), 'someone');
      await tester.enterText(_field('Password'), password);
      await tester.enterText(_field('Confirm Password'), confirm);
      await tester.tap(find.widgetWithText(FilledButton, 'Create Account'));
      await tester.pumpAndSettle();
    });

    testWidgets('a password breaking the password rules is refused', (
      tester,
    ) async {
      final posts = await submit(tester, password: 'short', confirm: 'short');
      expect(
        find.text('Password must be at least 15 characters long'),
        findsOneWidget,
      );
      expect(posts, isEmpty);
    });

    testWidgets('a confirmation that does not match is refused', (
      tester,
    ) async {
      final posts = await submit(tester, confirm: 'something else entirely');
      expect(find.text("Passwords don't match"), findsOneWidget);
      expect(posts, isEmpty);
    });

    testWidgets('a valid form creates the account', (tester) async {
      var signedUp = false;
      final posts = await submit(tester, onSuccess: () => signedUp = true);
      expect(posts, hasLength(1));
      expect(posts.single.url.path, endsWith('/users'));
      expect(json.decode(posts.single.body), {
        'username': 'someone',
        'password': _validPassword,
      });
      expect(signedUp, isTrue);
    });
  });
}
