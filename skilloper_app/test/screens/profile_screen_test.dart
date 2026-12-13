import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/screens/profile_screen.dart';
import 'package:skilloper_app/services/auth_service.dart';

Future<void> _showProfile(WidgetTester tester, {required bool isAdmin}) async {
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
  await tester.pumpWidget(MaterialApp(home: ProfileScreen(onLogout: () {})));
}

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
}
