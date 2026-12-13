import 'package:flutter_test/flutter_test.dart';
import 'package:skilloper_app/theme/app_colors.dart';
import 'package:skilloper_app/utils/score_band.dart';

void main() {
  test('scores fall into Low, Medium and High at 60 and 80', () {
    expect(ScoreBand.of(0), ScoreBand.low);
    expect(ScoreBand.of(59), ScoreBand.low);
    expect(ScoreBand.of(60), ScoreBand.medium);
    expect(ScoreBand.of(79), ScoreBand.medium);
    expect(ScoreBand.of(80), ScoreBand.high);
    expect(ScoreBand.of(100), ScoreBand.high);
  });

  test('bands keep the colours of the results and History screens', () {
    expect(ScoreBand.low.color, AppColors.error);
    expect(ScoreBand.medium.color, AppColors.achievement);
    expect(ScoreBand.high.color, AppColors.success);
  });
}
