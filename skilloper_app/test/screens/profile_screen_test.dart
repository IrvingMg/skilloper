import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/screens/profile_screen.dart';
import 'package:skilloper_app/services/auth_service.dart';

const _validPassword = 'a long enough new password';

Future<void> _showProfile(
  WidgetTester tester, {
  required bool isAdmin,
  VoidCallback? onLogout,
}) async {
  FlutterSecureStorage.setMockInitialValues({});
  await AuthService().updateCurrentUser({
    'id': 1,
    'username': 'someone',
    'is_admin': isAdmin,
    'plan': 'premium',
    'generation_provider': 'Anthropic',
    'max_generation_questions': 30,
    'max_study_notes_kb': 100,
    'created_at': '2026-01-01T00:00:00Z',
  });
  await tester.binding.setSurfaceSize(const Size(800, 1400));
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    MaterialApp(home: ProfileScreen(onLogout: onLogout ?? () {})),
  );
}

/// Fakes the server, answering every request with [response] and keeping
/// the requests sent.
Future<List<http.Request>> _withServer(
  http.Response Function(http.Request request) response,
  Future<void> Function() body,
) async {
  final requests = <http.Request>[];
  await http.runWithClient(body, () {
    return MockClient((request) async {
      requests.add(request);
      return response(request);
    });
  });
  return requests;
}

Finder _field(String label) => find.widgetWithText(TextFormField, label);

Finder _dialogButton(String label) => find.widgetWithText(FilledButton, label);

Future<void> _openDialog(WidgetTester tester, String tile) async {
  await tester.tap(find.widgetWithText(ListTile, tile));
  await tester.pumpAndSettle();
}

Future<void> _fillChangePassword(
  WidgetTester tester, {
  String current = 'old password',
  String newPassword = _validPassword,
  String confirm = _validPassword,
}) async {
  await tester.enterText(_field('Current Password'), current);
  await tester.enterText(_field('New Password'), newPassword);
  await tester.enterText(_field('Confirm New Password'), confirm);
}

http.Response _ok(Map<String, Object> body) =>
    http.Response(json.encode(body), 200);

void main() {
  testWidgets('an Admin sees the Admin section with its two screens', (
    tester,
  ) async {
    await _showProfile(tester, isAdmin: true);
    expect(find.text('Generation'), findsOneWidget);
    expect(find.text('Account'), findsOneWidget);
    expect(find.text('Admin'), findsOneWidget);
    expect(find.text('Users & invites'), findsOneWidget);
    expect(find.text('Server settings'), findsOneWidget);
    expect(find.text('Delete Account'), findsNothing);
  });

  testWidgets('a user who is not an Admin sees no Admin section', (
    tester,
  ) async {
    await _showProfile(tester, isAdmin: false);
    expect(find.text('Generation'), findsOneWidget);
    expect(find.text('Account'), findsOneWidget);
    expect(find.text('Admin'), findsNothing);
    expect(find.text('Users & invites'), findsNothing);
    expect(find.text('Server settings'), findsNothing);
    expect(find.text('Delete Account'), findsOneWidget);
  });

  group('Change Password', () {
    Future<void> expectRefused(
      WidgetTester tester,
      String error, {
      String current = 'old password',
      String newPassword = _validPassword,
      String confirm = _validPassword,
    }) async {
      final requests = await _withServer((_) => _ok({}), () async {
        await _showProfile(tester, isAdmin: true);
        await _openDialog(tester, 'Change Password');
        await _fillChangePassword(
          tester,
          current: current,
          newPassword: newPassword,
          confirm: confirm,
        );
        await tester.tap(_dialogButton('Update'));
        await tester.pumpAndSettle();
      });
      expect(find.text(error), findsOneWidget);
      expect(find.byType(AlertDialog), findsOneWidget);
      expect(requests, isEmpty);
    }

    testWidgets('an empty current password is refused', (tester) async {
      await expectRefused(tester, 'Please enter your password', current: '');
    });

    testWidgets('a new password breaking the password rules is refused', (
      tester,
    ) async {
      await expectRefused(
        tester,
        'Password must be at least 15 characters long',
        newPassword: 'short',
        confirm: 'short',
      );
    });

    testWidgets('a confirmation that does not match is refused', (
      tester,
    ) async {
      await expectRefused(
        tester,
        "Passwords don't match",
        confirm: 'something else entirely',
      );
    });

    testWidgets('a valid form sends the change and closes', (tester) async {
      final requests = await _withServer((_) => _ok({'token': 't'}), () async {
        await _showProfile(tester, isAdmin: true);
        await _openDialog(tester, 'Change Password');
        await _fillChangePassword(tester);
        await tester.tap(_dialogButton('Update'));
        await tester.pumpAndSettle();
      });
      expect(requests, hasLength(1));
      expect(requests.single.method, 'PUT');
      expect(requests.single.url.path, endsWith('/users/me/password'));
      expect(json.decode(requests.single.body), {
        'current_password': 'old password',
        'new_password': _validPassword,
      });
      expect(find.byType(AlertDialog), findsNothing);
      expect(find.text('Password updated successfully'), findsOneWidget);
    });

    testWidgets('Enter on the last field submits', (tester) async {
      final requests = await _withServer((_) => _ok({'token': 't'}), () async {
        await _showProfile(tester, isAdmin: true);
        await _openDialog(tester, 'Change Password');
        await _fillChangePassword(tester);
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
      });
      expect(requests, hasLength(1));
      expect(find.byType(AlertDialog), findsNothing);
    });

    testWidgets('an error from the server keeps the dialog open', (
      tester,
    ) async {
      await _withServer(
        (_) => http.Response(
          json.encode({
            'error': 'invalid credentials',
            'code': 'INVALID_CREDENTIALS',
          }),
          401,
        ),
        () async {
          await _showProfile(tester, isAdmin: true);
          await _openDialog(tester, 'Change Password');
          await _fillChangePassword(tester);
          await tester.tap(_dialogButton('Update'));
          await tester.pumpAndSettle();
        },
      );
      expect(find.byType(AlertDialog), findsOneWidget);
      expect(
        find.text('Incorrect password. Please try again.'),
        findsOneWidget,
      );
    });
  });

  group('Reset History', () {
    testWidgets('an empty password is refused', (tester) async {
      final requests = await _withServer((_) => _ok({}), () async {
        await _showProfile(tester, isAdmin: true);
        await _openDialog(tester, 'Reset Quiz History');
        await tester.tap(_dialogButton('Reset History'));
        await tester.pumpAndSettle();
      });
      expect(find.text('Please enter your password'), findsOneWidget);
      expect(requests, isEmpty);
    });

    testWidgets('Enter submits with the password', (tester) async {
      final requests = await _withServer(
        (_) => _ok({'deleted_count': 3}),
        () async {
          await _showProfile(tester, isAdmin: true);
          await _openDialog(tester, 'Reset Quiz History');
          await tester.enterText(_field('Password'), 'my password');
          await tester.testTextInput.receiveAction(TextInputAction.done);
          await tester.pumpAndSettle();
        },
      );
      expect(requests, hasLength(1));
      expect(requests.single.url.path, endsWith('/users/me/history-clearance'));
      expect(json.decode(requests.single.body), {'password': 'my password'});
      expect(find.byType(AlertDialog), findsNothing);
      expect(find.text('Cleared 3 quiz attempts'), findsOneWidget);
    });
  });

  group('Delete Account', () {
    testWidgets('an empty password is refused', (tester) async {
      final requests = await _withServer((_) => _ok({}), () async {
        await _showProfile(tester, isAdmin: false);
        await _openDialog(tester, 'Delete Account');
        await tester.tap(_dialogButton('Delete Account'));
        await tester.pumpAndSettle();
      });
      expect(find.text('Please enter your password'), findsOneWidget);
      expect(requests, isEmpty);
    });

    testWidgets('Enter submits with the password and logs out', (tester) async {
      var loggedOut = false;
      final requests = await _withServer((_) => _ok({}), () async {
        await _showProfile(
          tester,
          isAdmin: false,
          onLogout: () => loggedOut = true,
        );
        await _openDialog(tester, 'Delete Account');
        await tester.enterText(_field('Password'), 'my password');
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
      });
      expect(requests, hasLength(1));
      expect(requests.single.url.path, endsWith('/users/me/deletion'));
      expect(json.decode(requests.single.body), {'password': 'my password'});
      expect(loggedOut, isTrue);
    });
  });
}
