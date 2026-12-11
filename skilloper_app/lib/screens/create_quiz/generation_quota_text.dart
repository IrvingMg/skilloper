import 'package:material_ui/material_ui.dart';

import '../../models/generation.dart';
import '../../theme/app_colors.dart';
import '../../utils/date_formatter.dart';

/// Tells the user how many questions they can still generate, next to a question count.
class GenerationQuotaText extends StatelessWidget {
  final GenerationQuota? quota;
  final int requested;

  const GenerationQuotaText({
    required this.quota,
    required this.requested,
    super.key,
  });

  @override
  Widget build(BuildContext context) {
    final quota = this.quota;
    if (quota == null || quota.unlimited) return const SizedBox.shrink();

    final next = quota.nextAvailableAt;
    final Color background;
    final Color foreground;
    final String? note;
    if (quota.remaining == 0) {
      // errorContainer is nearly white, too faint next to the amber badge.
      background = AppColors.error.withValues(alpha: 0.15);
      foreground = AppColors.onErrorContainer;
      note = next != null
          ? 'More become available ${formatUpcomingTime(next)}.'
          : 'Your daily limit is used up.';
    } else if (!quota.allows(requested)) {
      background = AppColors.warningContainer;
      foreground = AppColors.onWarningContainer;
      note = 'Lower the number to generate.';
    } else {
      background = AppColors.primaryContainer;
      foreground = AppColors.onPrimaryContainer;
      note = null;
    }

    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            key: const ValueKey('quota-badge'),
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
            decoration: BoxDecoration(
              color: background,
              borderRadius: BorderRadius.circular(999),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(Icons.auto_awesome, size: 14, color: foreground),
                const SizedBox(width: 6),
                Text(
                  '${quota.remaining} of ${quota.limit} left today',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: foreground,
                  ),
                ),
              ],
            ),
          ),
          if (note != null) ...[
            const SizedBox(height: 4),
            Text(note, style: TextStyle(fontSize: 12, color: foreground)),
          ],
        ],
      ),
    );
  }
}
