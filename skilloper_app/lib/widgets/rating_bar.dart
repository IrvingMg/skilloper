import 'package:material_ui/material_ui.dart';

import '../services/api_service.dart';
import '../theme/app_colors.dart';
import '../theme/app_icons.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';

const _quickReasons = ['Wrong answer', 'Unclear', 'Too easy', 'Off-topic'];

/// Thumbs up / thumbs down Rating for a question whose answer has been revealed.
/// Tapping the active thumb clears the Rating.
class RatingBar extends StatefulWidget {
  final int quizId;
  final int questionId;
  final String? initialRating;
  final ValueChanged<String?>? onChanged;

  const RatingBar({
    required this.quizId,
    required this.questionId,
    this.initialRating,
    this.onChanged,
    super.key,
  });

  @override
  State<RatingBar> createState() => _RatingBarState();
}

class _RatingBarState extends State<RatingBar> {
  final ApiService _apiService = ApiService();
  String? _rating;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    _rating = widget.initialRating;
  }

  @override
  void didUpdateWidget(RatingBar oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.questionId != widget.questionId) {
      _rating = widget.initialRating;
    }
  }

  Future<void> _tap(String rating) async {
    if (_saving) return;
    if (_rating == rating) {
      await _save(null);
      return;
    }
    if (rating == 'down') {
      final reason = await _askReason();
      if (reason == null || !mounted) return;
      await _save('down', reason: reason);
      return;
    }
    await _save('up');
  }

  Future<void> _save(String? rating, {String? reason}) async {
    final previous = _rating;
    setState(() {
      _saving = true;
      _rating = rating;
    });
    try {
      if (rating == null) {
        await _apiService.clearRating(widget.quizId, widget.questionId);
      } else {
        await _apiService.setRating(
          widget.quizId,
          widget.questionId,
          rating,
          reason: reason,
        );
      }
      widget.onChanged?.call(rating);
    } on Exception catch (e) {
      if (mounted) {
        setState(() => _rating = previous);
        showErrorSnackBar(context, formatErrorMessage(e.toString()));
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<String?> _askReason() {
    final controller = TextEditingController();
    return showDialog<String>(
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
                  for (final reason in _quickReasons)
                    ChoiceChip(
                      label: Text(reason),
                      selected: controller.text == reason,
                      onSelected: (_) =>
                          setState(() => controller.text = reason),
                    ),
                ],
              ),
              const SizedBox(height: 12),
              TextField(
                controller: controller,
                maxLength: 500,
                maxLines: 2,
                onChanged: (_) => setState(() {}),
                decoration: const InputDecoration(
                  hintText: 'Optional details',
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
              onPressed: () => Navigator.pop(context, controller.text.trim()),
              child: const Text('Mark to fix'),
            ),
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        const Text(
          'Rate this question',
          style: TextStyle(fontSize: 13, color: AppColors.textSecondary),
        ),
        const SizedBox(width: 4),
        IconButton(
          tooltip: _rating == 'up' ? 'Remove thumbs up' : 'Good question',
          onPressed: _saving ? null : () => _tap('up'),
          icon: Icon(
            _rating == 'up' ? Icons.thumb_up : Icons.thumb_up_outlined,
            size: AppIconSizes.md,
            color: _rating == 'up' ? AppColors.success : AppColors.textTertiary,
          ),
        ),
        IconButton(
          tooltip: _rating == 'down' ? 'Remove thumbs down' : 'Needs a fix',
          onPressed: _saving ? null : () => _tap('down'),
          icon: Icon(
            _rating == 'down' ? Icons.thumb_down : Icons.thumb_down_outlined,
            size: AppIconSizes.md,
            color: _rating == 'down' ? AppColors.error : AppColors.textTertiary,
          ),
        ),
      ],
    );
  }
}
