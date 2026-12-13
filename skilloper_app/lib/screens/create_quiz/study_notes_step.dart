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

int _notesBytes(String text) => utf8.encode(_withoutImages(text)).length;

int get _maxNotesBytes => AuthService().currentUser?.maxStudyNotesBytes ?? 0;

/// The most questions one Generation may ask for, as the server last said.
int get maxGenerationQuestions =>
    AuthService().currentUser?.maxGenerationQuestions ?? 1;

/// Whether [text] can be sent as Study Notes: not blank and within the size limit.
bool studyNotesUsable(String text) =>
    text.trim().isNotEmpty && _notesBytes(text) <= _maxNotesBytes;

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

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Study Notes',
          style: TextStyle(fontSize: 24, fontWeight: FontWeight.w700),
        ),
        const SizedBox(height: 8),
        StudyNotesInput(
          controller: widget.studyNotesController,
          enabled: !widget.isGenerating,
        ),
        const SizedBox(height: 24),
        const Text(
          'Number of questions',
          style: TextStyle(fontWeight: FontWeight.w600),
        ),
        const SizedBox(height: 8),
        SliderNumberField(
          value: widget.questionCount,
          min: 1,
          max: maxGenerationQuestions,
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
                  studyNotesUsable(widget.studyNotesController.text) &&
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

/// Paste or upload Study Notes, with their size and where they are sent.
class StudyNotesInput extends StatefulWidget {
  final TextEditingController controller;
  final bool enabled;

  const StudyNotesInput({
    required this.controller,
    this.enabled = true,
    super.key,
  });

  @override
  State<StudyNotesInput> createState() => _StudyNotesInputState();
}

class _StudyNotesInputState extends State<StudyNotesInput> {
  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_refresh);
  }

  @override
  void dispose() {
    widget.controller.removeListener(_refresh);
    super.dispose();
  }

  void _refresh() => setState(() {});

  int get _bytes => _notesBytes(widget.controller.text);
  bool get _tooLarge => _bytes > _maxNotesBytes;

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
      widget.controller.text = utf8.decode(file.bytes!, allowMalformed: true);
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    }
  }

  @override
  Widget build(BuildContext context) {
    final kb = (_bytes / 1024).toStringAsFixed(1);
    final limitKb = _maxNotesBytes ~/ 1024;
    final pages = (_bytes / GenerationLimits.bytesPerPage).ceil();
    final hasImages = _imagePatterns.any(
      (p) => p.hasMatch(widget.controller.text),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        const Text(
          'Paste your Study Notes or upload a .md or .txt file. Questions will use only facts from them.',
          style: TextStyle(color: AppColors.textSecondary),
        ),
        const SizedBox(height: 16),
        Row(
          children: [
            OutlinedButton.icon(
              onPressed: widget.enabled ? _upload : null,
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
          controller: widget.controller,
          enabled: widget.enabled,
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
        const SizedBox(height: 8),
        _Notice(
          icon: Icons.privacy_tip_outlined,
          text:
              "Your notes, your generation instructions and what you've told us through Ratings are sent to ${AuthService().currentUser?.generationProvider ?? 'the AI provider'} to write the questions. Skilloper doesn't store your notes.",
        ),
      ],
    );
  }
}

/// Asks for Study Notes for follow-up Generations, starting from [initial]; returns them, or null if cancelled.
Future<String?> showStudyNotesDialog(
  BuildContext context, {
  String initial = '',
}) {
  return showDialog<String>(
    context: context,
    builder: (context) => _StudyNotesDialog(initial: initial),
  );
}

class _StudyNotesDialog extends StatefulWidget {
  final String initial;

  const _StudyNotesDialog({required this.initial});

  @override
  State<_StudyNotesDialog> createState() => _StudyNotesDialogState();
}

class _StudyNotesDialogState extends State<_StudyNotesDialog> {
  late final _controller = TextEditingController(text: widget.initial);

  @override
  void initState() {
    super.initState();
    _controller.addListener(_refresh);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _refresh() => setState(() {});

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Your Study Notes'),
      content: SizedBox(
        width: 560,
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              const Text(
                'New questions are written from your Study Notes. They are kept until you leave this screen.',
              ),
              const SizedBox(height: 12),
              StudyNotesInput(controller: _controller),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        ElevatedButton(
          onPressed: studyNotesUsable(_controller.text)
              ? () => Navigator.pop(context, _controller.text)
              : null,
          child: const Text('Continue'),
        ),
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
