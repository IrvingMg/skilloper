import 'dart:convert';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/limits.dart';
import '../../models/generation.dart';
import '../../services/api_service.dart';
import '../../services/auth_service.dart';
import '../../theme/app_colors.dart';
import '../../theme/app_icons.dart';
import '../../utils/date_formatter.dart';
import '../../utils/snackbar_helper.dart';
import '../../widgets/slider_number_field.dart';
import 'generation_quota_text.dart';

// Mirrors the server, which removes images before measuring Study Notes.
final _imagePatterns = [
  RegExp(r'!\[[^\]]*\](\([^)]*\)|\[[^\]]*\])'),
  RegExp(r'<img\b[^>]*>', caseSensitive: false),
  RegExp(r'data:[\w.+-]+/[\w.+-]+;base64,[A-Za-z0-9+/=\s]*'),
];

String _withoutImages(String text) =>
    _imagePatterns.fold(text, (t, p) => t.replaceAll(p, ''));

/// Study Notes input for generating a new quiz: paste or upload, size, count and focus.
class StudyNotesStep extends StatefulWidget {
  final TextEditingController studyNotesController;
  final TextEditingController focusController;
  final int questionCount;
  final ValueChanged<int> onQuestionCountChanged;
  final VoidCallback onGenerate;
  final bool isGenerating;
  final int generatedCount;

  const StudyNotesStep({
    required this.studyNotesController,
    required this.focusController,
    required this.questionCount,
    required this.onQuestionCountChanged,
    required this.onGenerate,
    required this.isGenerating,
    required this.generatedCount,
    super.key,
  });

  @override
  State<StudyNotesStep> createState() => _StudyNotesStepState();
}

class _StudyNotesStepState extends State<StudyNotesStep> {
  GenerationQuota? _quota;

  @override
  void initState() {
    super.initState();
    widget.studyNotesController.addListener(_refresh);
    _loadQuota();
  }

  @override
  void didUpdateWidget(StudyNotesStep oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.isGenerating && !widget.isGenerating) _loadQuota();
  }

  Future<void> _loadQuota() async {
    try {
      final quota = await ApiService().getGenerationQuota();
      if (mounted) setState(() => _quota = quota);
    } on Exception {
      // The server still enforces the quota when generating.
    }
  }

  @override
  void dispose() {
    widget.studyNotesController.removeListener(_refresh);
    super.dispose();
  }

  void _refresh() => setState(() {});

  int get _bytes =>
      utf8.encode(_withoutImages(widget.studyNotesController.text)).length;
  bool get _tooLarge => _bytes > GenerationLimits.maxNotesBytes;
  bool get _hasNotes => widget.studyNotesController.text.trim().isNotEmpty;

  Future<void> _upload() async {
    try {
      final result = await FilePicker.platform.pickFiles(
        type: FileType.custom,
        allowedExtensions: GenerationLimits.studyNotesExtensions,
      );
      final file = result?.files.single;
      if (file == null || file.bytes == null) return;

      final ext = file.name.contains('.')
          ? file.name.split('.').last.toLowerCase()
          : '';
      if (!GenerationLimits.studyNotesExtensions.contains(ext)) {
        if (mounted) {
          showErrorSnackBar(context, 'Please choose a .md or .txt file');
        }
        return;
      }
      widget.studyNotesController.text = utf8.decode(
        file.bytes!,
        allowMalformed: true,
      );
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    }
  }

  @override
  Widget build(BuildContext context) {
    final kb = (_bytes / 1024).toStringAsFixed(1);
    const limitKb = GenerationLimits.maxNotesBytes ~/ 1024;
    final pages = (_bytes / GenerationLimits.bytesPerPage).ceil();
    final hasImages = _imagePatterns.any(
      (p) => p.hasMatch(widget.studyNotesController.text),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Study Notes',
          style: TextStyle(fontSize: 24, fontWeight: FontWeight.w700),
        ),
        const SizedBox(height: 8),
        const Text(
          'Paste your Study Notes or upload a .md or .txt file. Questions will use only facts from them.',
          style: TextStyle(color: AppColors.textSecondary),
        ),
        const SizedBox(height: 16),
        Row(
          children: [
            OutlinedButton.icon(
              onPressed: widget.isGenerating ? null : _upload,
              icon: const Icon(Icons.upload_file),
              label: const Text('Upload file'),
            ),
            const Spacer(),
            Text(
              '$kb KB of $limitKb KB · ~$pages ${pages == 1 ? 'page' : 'pages'}',
              style: TextStyle(
                fontSize: 12,
                color: _tooLarge ? AppColors.error : AppColors.textSecondary,
                fontWeight: _tooLarge ? FontWeight.w600 : FontWeight.normal,
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
        TextField(
          controller: widget.studyNotesController,
          enabled: !widget.isGenerating,
          maxLines: 14,
          minLines: 8,
          decoration: InputDecoration(
            hintText: 'Paste your Study Notes here',
            border: const OutlineInputBorder(),
            errorText: _tooLarge
                ? 'Your Study Notes are over the $limitKb KB limit. Shorten them to continue.'
                : null,
          ),
        ),
        if (hasImages) ...[
          const SizedBox(height: 8),
          const _Notice(
            icon: Icons.image_not_supported_outlined,
            text:
                'Images will be removed: only the text of your Study Notes is used.',
          ),
        ],
        const SizedBox(height: 24),
        const Text(
          'Number of questions',
          style: TextStyle(fontWeight: FontWeight.w600),
        ),
        const SizedBox(height: 8),
        SliderNumberField(
          value: widget.questionCount,
          min: 1,
          max: GenerationLimits.maxQuestions,
          onChanged: widget.isGenerating ? null : widget.onQuestionCountChanged,
        ),
        GenerationQuotaText(quota: _quota, requested: widget.questionCount),
        const SizedBox(height: 16),
        TextField(
          controller: widget.focusController,
          enabled: !widget.isGenerating,
          maxLength: GenerationLimits.maxFocusLength,
          decoration: const InputDecoration(
            labelText: 'Focus (optional)',
            hintText: 'For example: only chapter 3',
            border: OutlineInputBorder(),
          ),
        ),
        const SizedBox(height: 8),
        _Notice(
          icon: Icons.privacy_tip_outlined,
          text:
              'Your Study Notes are sent to ${AuthService().currentUser?.generationProvider ?? 'the AI provider'} to write the questions, and are kept with the quiz when you save it.',
        ),
        const SizedBox(height: 24),
        if (widget.isGenerating)
          const _GeneratingIndicator()
        else ...[
          if (widget.generatedCount > 0) ...[
            _Notice(
              icon: Icons.check_circle_outline,
              text:
                  '${widget.generatedCount} questions generated. Continue to review them, or generate again to replace them.',
            ),
            const SizedBox(height: 12),
          ],
          SizedBox(
            width: double.infinity,
            child: ElevatedButton.icon(
              onPressed:
                  _hasNotes &&
                      !_tooLarge &&
                      (_quota?.allows(widget.questionCount) ?? true)
                  ? widget.onGenerate
                  : null,
              icon: const Icon(Icons.auto_awesome),
              label: Text(
                widget.generatedCount > 0
                    ? 'Generate again'
                    : 'Generate questions',
              ),
            ),
          ),
        ],
      ],
    );
  }
}

class _GeneratingIndicator extends StatelessWidget {
  const _GeneratingIndicator();

  @override
  Widget build(BuildContext context) {
    return const Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        LinearProgressIndicator(),
        SizedBox(height: 12),
        Text(
          'Writing questions from your Study Notes…',
          style: TextStyle(fontWeight: FontWeight.w600),
        ),
        SizedBox(height: 4),
        Text(
          'This usually takes 30 seconds to 2 minutes. You can leave this screen open.',
          style: TextStyle(fontSize: 12, color: AppColors.textSecondary),
        ),
      ],
    );
  }
}

class _Notice extends StatelessWidget {
  final IconData icon;
  final String text;

  const _Notice({required this.icon, required this.text});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: AppColors.infoContainer,
        borderRadius: AppRadius.smAll,
        border: Border.all(color: AppColors.info.withValues(alpha: 0.4)),
      ),
      child: Row(
        children: [
          Icon(icon, color: AppColors.info, size: AppIconSizes.md),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              text,
              style: const TextStyle(
                fontSize: 13,
                color: AppColors.onInfoContainer,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
