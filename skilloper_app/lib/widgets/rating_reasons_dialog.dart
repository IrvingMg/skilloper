import 'package:material_ui/material_ui.dart';

import '../constants/limits.dart';
import '../models/rating.dart';
import '../theme/app_colors.dart';

/// Asks what is wrong with a question: several quick reasons and an optional note.
/// Returns null when cancelled.
Future<ThumbsDownDetails?> showRatingReasonsDialog(
  BuildContext context, {
  ThumbsDownDetails initial = const ThumbsDownDetails(),
}) {
  final selected = <String>{...initial.reasons};
  final controller = TextEditingController(text: initial.note ?? '');
  return showDialog<ThumbsDownDetails>(
    context: context,
    builder: (context) => StatefulBuilder(
      builder: (context, setState) => AlertDialog(
        scrollable: true,
        title: const Text("What's wrong with this question?"),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                for (final reason in RatingReason.all)
                  FilterChip(
                    label: Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(reason.label),
                        if (reason.help != null)
                          Text(
                            reason.help!,
                            style: const TextStyle(
                              fontSize: 11,
                              color: AppColors.textSecondary,
                            ),
                          ),
                      ],
                    ),
                    selected: selected.contains(reason.code),
                    onSelected: (on) => setState(
                      () => on
                          ? selected.add(reason.code)
                          : selected.remove(reason.code),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 12),
            TextField(
              controller: controller,
              maxLength: QuizLimits.maxRatingNoteLength,
              maxLines: 2,
              decoration: const InputDecoration(
                hintText: 'Optional note',
                border: OutlineInputBorder(),
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          ElevatedButton(
            onPressed: () => Navigator.pop(
              context,
              ThumbsDownDetails(
                reasons: RatingReason.all
                    .map((r) => r.code)
                    .where(selected.contains)
                    .toList(),
                note: controller.text.trim(),
              ),
            ),
            child: const Text('Mark to fix'),
          ),
        ],
      ),
    ),
  );
}
