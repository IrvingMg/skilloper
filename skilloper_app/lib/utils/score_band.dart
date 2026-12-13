import 'package:material_ui/material_ui.dart';

import '../theme/app_colors.dart';

enum ScoreBand {
  low(AppColors.error),
  medium(AppColors.achievement),
  high(AppColors.success);

  static const int lowBelow = 60;
  static const int highFrom = 80;

  final Color color;

  const ScoreBand(this.color);

  static ScoreBand of(int score) {
    if (score >= highFrom) return high;
    if (score >= lowBelow) return medium;
    return low;
  }
}
