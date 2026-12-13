import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:skilloper_app/widgets/rating_bar.dart';

void main() {
  testWidgets('thumbs down reason fits on a phone with the keyboard open', (
    tester,
  ) async {
    // iPhone 11 with the keyboard and its suggestion bar open
    tester.view.physicalSize = const Size(828, 1792);
    tester.view.devicePixelRatio = 2;
    tester.view.viewInsets = const FakeViewPadding(bottom: 672);
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: Center(child: RatingBar(quizId: 1, questionId: 1)),
        ),
      ),
    );
    await tester.tap(find.byTooltip('Needs a fix'));
    await tester.pumpAndSettle();

    expect(tester.takeException(), isNull);
    final button = find.text('Mark to fix');
    await tester.ensureVisible(button);
    expect(tester.getRect(button).bottom, lessThanOrEqualTo(896 - 336));
  });
}
