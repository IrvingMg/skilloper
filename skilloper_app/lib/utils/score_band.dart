import 'package:material_ui/material_ui.dart';

import '../theme/app_colors.dart';

enum ScoreBand {
  low(AppColors.error),
  medium(AppColors.achievement),
  high(AppColors.success);

  final Color color;

  const ScoreBand(this.color);

  static ScoreBand of(int score) {
    if (score >= 80) return high;
    if (score >= 60) return medium;
    return low;
  }
}
