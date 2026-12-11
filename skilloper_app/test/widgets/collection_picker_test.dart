import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/collection.dart';
import 'package:skilloper_app/widgets/collection_picker.dart';

void main() {
  const existing = FlatCollectionItem(id: 1, name: 'Go', fullPath: 'Go');

  Future<List<int?>> pumpPicker(
    WidgetTester tester, {
    List<FlatCollectionItem> collections = const [],
    List<String>? created,
  }) async {
    final changes = <int?>[];
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: CollectionPicker(
            collections: collections,
            selectedId: null,
            onChanged: changes.add,
            onCreate: (name) async {
              created?.add(name);
              return FlatCollectionItem(id: 7, name: name, fullPath: name);
            },
          ),
        ),
      ),
    );
    return changes;
  }

  testWidgets('offers New collection even with no collections', (tester) async {
    await pumpPicker(tester);
    await tester.tap(find.text('No collection'));
    await tester.pumpAndSettle();

    expect(find.text('New collection…'), findsOneWidget);
  });

  testWidgets('explains what a collection is', (tester) async {
    await pumpPicker(tester);
    expect(find.textContaining('like a folder'), findsOneWidget);
  });

  testWidgets('lists existing collections', (tester) async {
    await pumpPicker(tester, collections: const [existing]);
    await tester.tap(find.text('No collection'));
    await tester.pumpAndSettle();

    expect(find.text('Go'), findsOneWidget);
  });

  testWidgets('New collection creates one and selects it', (tester) async {
    final created = <String>[];
    final changes = await pumpPicker(tester, created: created);

    await tester.tap(find.text('No collection'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('New collection…').last);
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextFormField), 'Kubernetes');
    await tester.tap(find.text('Create'));
    await tester.pumpAndSettle();

    expect(created, ['Kubernetes']);
    expect(changes, [7]);
  });

  testWidgets('cancelling New collection keeps the selection', (tester) async {
    final created = <String>[];
    final changes = await pumpPicker(tester, created: created);

    await tester.tap(find.text('No collection'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('New collection…').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(created, isEmpty);
    expect(changes, isEmpty);
    expect(find.text('No collection'), findsOneWidget);
  });
}
