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
    final String text;
    if (quota.remaining == 0) {
      text =
          'You have used all ${quota.limit} questions of your daily limit.'
          '${next != null ? ' More become available ${formatUpcomingTime(next)}.' : ''}';
    } else if (!quota.allows(requested)) {
      text =
          'Only ${quota.remaining} of your ${quota.limit} daily questions are left. Lower the number to generate.';
    } else {
      text =
          'You can generate ${quota.remaining} more questions today (limit ${quota.limit} per 24 hours).';
    }

    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Text(
        text,
        style: TextStyle(
          fontSize: 12,
          color: quota.allows(requested)
              ? AppColors.textSecondary
              : AppColors.error,
        ),
      ),
    );
  }
}
