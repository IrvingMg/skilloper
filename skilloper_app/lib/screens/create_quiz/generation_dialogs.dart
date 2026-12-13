import 'dart:async';
import 'dart:math';

import 'package:material_ui/material_ui.dart';

import '../../constants/limits.dart';
import '../../models/draft_quiz.dart';
import '../../models/generation.dart';
import '../../services/api_service.dart';
import '../../theme/app_colors.dart';
import '../../utils/date_formatter.dart';
import '../../utils/snackbar_helper.dart';
import '../../widgets/slider_number_field.dart';
import 'generation_quota_text.dart';
import 'study_notes_step.dart' show maxGenerationQuestions;

class GenerateMoreRequest {
  final int count;
  final String focus;

  const GenerateMoreRequest(this.count, this.focus);
}

/// Asks how many questions to add and an optional focus.
Future<GenerateMoreRequest?> showGenerateMoreDialog(
  BuildContext context, {
  GenerationQuota? quota,
}) {
  var count = min(5, maxGenerationQuestions);
  final focus = TextEditingController();
  return showDialog<GenerateMoreRequest>(
    context: context,
    builder: (context) => StatefulBuilder(
      builder: (context, setState) => AlertDialog(
        title: const Text('Generate more questions'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              "New questions come from this quiz's Study Notes and avoid repeating existing ones. Questions you rated thumbs up are used as examples.",
              style: TextStyle(color: AppColors.textSecondary),
            ),
            const SizedBox(height: 16),
            const Text('Number of questions'),
            const SizedBox(height: 8),
            SliderNumberField(
              value: count,
              min: 1,
              max: maxGenerationQuestions,
              onChanged: (v) => setState(() => count = v),
            ),
            GenerationQuotaText(quota: quota, requested: count),
            const SizedBox(height: 16),
            TextField(
              controller: focus,
              maxLength: GenerationLimits.maxFocusLength,
              decoration: const InputDecoration(
                labelText: 'Focus (optional)',
                hintText: 'For example: only chapter 3',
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
            onPressed: (quota?.allows(count) ?? true)
                ? () => Navigator.pop(
                    context,
                    GenerateMoreRequest(count, focus.text.trim()),
                  )
                : null,
            child: const Text('Generate'),
          ),
        ],
      ),
    ),
  );
}

/// Asks why a question should be regenerated, warning first for liked questions.
/// Returns the reason (possibly empty), or null when cancelled.
Future<String?> showRegenerateDialog(
  BuildContext context,
  DraftQuestion question,
) async {
  if (question.rating == 'up') {
    final proceed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Replace a liked question?'),
        content: const Text(
          'You rated this question thumbs up. Regenerating replaces it with a new one.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Keep it'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            style: TextButton.styleFrom(foregroundColor: AppColors.warning),
            child: const Text('Regenerate anyway'),
          ),
        ],
      ),
    );
    if (proceed != true || !context.mounted) return null;
  }

  final description = question.ratingDescription;
  final reason = TextEditingController(
    text: description.length > GenerationLimits.maxFocusLength
        ? description.substring(0, GenerationLimits.maxFocusLength)
        : description,
  );
  return showDialog<String>(
    context: context,
    builder: (context) => AlertDialog(
      title: const Text('Regenerate question'),
      content: TextField(
        controller: reason,
        maxLength: GenerationLimits.maxFocusLength,
        maxLines: 3,
        decoration: const InputDecoration(
          labelText: 'What should be better? (optional)',
          hintText: 'For example: the answer is ambiguous',
          border: OutlineInputBorder(),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        ElevatedButton(
          onPressed: () => Navigator.pop(context, reason.text.trim()),
          child: const Text('Regenerate'),
        ),
      ],
    ),
  );
}

/// Starts a Generation and waits for it behind a blocking progress dialog.
/// Returns the completed Generation, or null after showing why it failed.
Future<Generation?> runGenerationWithProgress(
  BuildContext context,
  Map<String, dynamic> body, {
  required String message,
}) async {
  final api = ApiService();
  final navigator = Navigator.of(context);
  unawaited(
    showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (context) => PopScope(
        canPop: false,
        child: AlertDialog(
          content: Row(
            children: [
              const CircularProgressIndicator(),
              const SizedBox(width: 20),
              Expanded(
                child: Text(
                  '$message\nThis can take up to 2 minutes.',
                  style: const TextStyle(height: 1.4),
                ),
              ),
            ],
          ),
        ),
      ),
    ),
  );

  Generation? result;
  String? error;
  try {
    final started = await api.startGeneration(body);
    result = await api.waitForGeneration(started.id);
    if (!result.isCompleted) {
      error = result.error ?? 'Generation failed, please try again';
      result = null;
    }
  } on Exception catch (e) {
    error = formatErrorMessage(e.toString());
  }

  navigator.pop();
  if (context.mounted) {
    if (error != null) {
      showErrorSnackBar(context, error);
    } else if (result != null && result.droppedCount > 0) {
      showWarningSnackBar(
        context,
        '${result.droppedCount} generated question(s) were invalid and dropped',
      );
    }
  }
  return result;
}
