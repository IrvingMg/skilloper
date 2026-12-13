import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/models/collection.dart';
import 'package:skilloper_app/widgets/collection_field.dart';

void main() {
  Future<void> pumpField(
    WidgetTester tester, {
    FlatCollectionItem? selected,
  }) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: CollectionField(selected: selected, onChanged: (_) {}),
        ),
      ),
    );
  }

  testWidgets('shows No collection when none is chosen', (tester) async {
    await pumpField(tester);
    expect(find.text('No collection'), findsOneWidget);
  });

  testWidgets('shows the full path of the chosen collection', (tester) async {
    await pumpField(
      tester,
      selected: const FlatCollectionItem(
        id: 3,
        name: 'Channels',
        fullPath: 'Go > Concurrency > Channels',
      ),
    );
    expect(find.text('Go > Concurrency > Channels'), findsOneWidget);
  });

  testWidgets('explains what a collection is', (tester) async {
    await pumpField(tester);
    expect(find.textContaining('like a folder'), findsOneWidget);
  });
}
