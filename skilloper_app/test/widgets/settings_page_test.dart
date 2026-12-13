import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/widgets/settings_page.dart';
import 'package:skilloper_app/widgets/settings_section.dart';

/// An editable page with one field, saved when Save is pressed.
class _EditablePage extends StatefulWidget {
  const _EditablePage({required this.onSaved});

  final VoidCallback onSaved;

  @override
  State<_EditablePage> createState() => _EditablePageState();
}

class _EditablePageState extends State<_EditablePage> {
  final _name = TextEditingController();
  String _saved = '';

  @override
  Widget build(BuildContext context) {
    return SettingsPage(
      title: 'Edit',
      changed: _name.text != _saved,
      onSave: () async {
        setState(() => _saved = _name.text);
        widget.onSaved();
      },
      children: [
        SettingsSection(
          title: 'Name',
          children: [
            TextField(controller: _name, onChanged: (_) => setState(() {})),
          ],
        ),
      ],
    );
  }
}

Future<void> _openPage(WidgetTester tester, {VoidCallback? onSaved}) async {
  await tester.pumpWidget(
    MaterialApp(
      home: Builder(
        builder: (context) => TextButton(
          onPressed: () => Navigator.push(
            context,
            MaterialPageRoute<void>(
              builder: (_) => _EditablePage(onSaved: onSaved ?? () {}),
            ),
          ),
          child: const Text('Open'),
        ),
      ),
    ),
  );
  await tester.tap(find.text('Open'));
  await tester.pumpAndSettle();
}

bool _saveEnabled(WidgetTester tester) => tester
    .widget<ButtonStyleButton>(
      find.ancestor(
        of: find.text('Save'),
        matching: find.bySubtype<ButtonStyleButton>(),
      ),
    )
    .enabled;

void main() {
  testWidgets('Save is enabled only when something changed', (tester) async {
    var saves = 0;
    await _openPage(tester, onSaved: () => saves++);
    expect(_saveEnabled(tester), isFalse);

    await tester.enterText(find.byType(TextField), 'Ada');
    await tester.pump();
    expect(_saveEnabled(tester), isTrue);

    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(saves, 1);
    expect(_saveEnabled(tester), isFalse);
  });

  testWidgets('leaving with unsaved changes asks first', (tester) async {
    await _openPage(tester);
    await tester.enterText(find.byType(TextField), 'Ada');
    await tester.pump();

    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    expect(find.text('Discard changes?'), findsOneWidget);

    await tester.tap(find.text('Keep editing'));
    await tester.pumpAndSettle();
    expect(find.text('Edit'), findsOneWidget);

    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Discard'));
    await tester.pumpAndSettle();
    expect(find.text('Open'), findsOneWidget);
  });

  testWidgets('leaving without changes does not ask', (tester) async {
    await _openPage(tester);
    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    expect(find.text('Discard changes?'), findsNothing);
    expect(find.text('Open'), findsOneWidget);
  });
}
