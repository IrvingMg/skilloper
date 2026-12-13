import 'package:material_ui/material_ui.dart';

import '../constants/limits.dart';
import '../models/generation.dart';
import '../services/api_service.dart';
import '../theme/app_colors.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';
import '../widgets/state_views.dart';

/// The user's own instructions for every Generation and whether their Ratings shape it.
class GenerationPreferencesScreen extends StatefulWidget {
  const GenerationPreferencesScreen({super.key});

  @override
  State<GenerationPreferencesScreen> createState() =>
      _GenerationPreferencesScreenState();
}

class _GenerationPreferencesScreenState
    extends State<GenerationPreferencesScreen> {
  final ApiService _apiService = ApiService();
  final _instructions = TextEditingController();
  GenerationPreferences _saved = const GenerationPreferences();
  bool _learnFromRatings = true;
  bool _isLoading = true;
  bool _isSaving = false;
  String? _error;

  /// Counted in runes, as the server counts them.
  int get _instructionsLength => _instructions.text.trim().runes.length;

  bool get _tooLong =>
      _instructionsLength > GenerationLimits.maxInstructionsLength;

  bool get _changed =>
      _instructions.text.trim() != _saved.instructions ||
      _learnFromRatings != _saved.learnFromRatings;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _instructions.dispose();
    super.dispose();
  }

  void _show(GenerationPreferences prefs) {
    _saved = prefs;
    _instructions.text = prefs.instructions;
    _learnFromRatings = prefs.learnFromRatings;
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });
    try {
      final prefs = await _apiService.getGenerationPreferences();
      if (mounted) setState(() => _show(prefs));
    } on Exception catch (e) {
      if (mounted) setState(() => _error = formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _save() async {
    setState(() => _isSaving = true);
    try {
      final prefs = await _apiService.updateGenerationPreferences(
        instructions: _instructions.text.trim(),
        learnFromRatings: _learnFromRatings,
      );
      if (!mounted) return;
      setState(() => _show(prefs));
      showSuccessSnackBar(context, 'Generation preferences saved');
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isSaving = false);
    }
  }

  Future<void> _clearLearned() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Clear learned feedback?'),
        content: const Text(
          'What was learned from the questions you rated down and then fixed '
          'is forgotten. Ratings on your questions stay.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Clear'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    try {
      await _apiService.clearFeedbackLog();
      final prefs = await _apiService.getGenerationPreferences();
      if (!mounted) return;
      setState(() => _saved = prefs);
      showSuccessSnackBar(context, 'Learned feedback cleared');
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.surfaceWhite,
      appBar: AppBar(title: const Text('Generation preferences')),
      body: _buildBody(),
    );
  }

  Widget _buildBody() {
    if (_isLoading) return const LoadingView();
    if (_error != null) {
      return ErrorStateView(
        title: 'Could not load generation preferences',
        subtitle: _error,
        onRetry: _load,
      );
    }
    return ListView(
      padding: const EdgeInsets.all(AppSpacing.pageSpacing),
      children: [
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 720),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TextField(
                  controller: _instructions,
                  minLines: 3,
                  maxLines: 8,
                  onChanged: (_) => setState(() {}),
                  decoration: InputDecoration(
                    labelText: 'Instructions for every generation',
                    hintText:
                        'For example: prefer scenario questions, keep explanations short',
                    border: const OutlineInputBorder(),
                    alignLabelWithHint: true,
                    counterText:
                        '$_instructionsLength/${GenerationLimits.maxInstructionsLength}',
                    errorText: _tooLong ? 'Too long' : null,
                  ),
                ),
                const SizedBox(height: 8),
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: const Text('Learn from my ratings'),
                  subtitle: const Text(
                    'Ratings from your other quizzes shape new questions',
                  ),
                  value: _learnFromRatings,
                  onChanged: (on) => setState(() => _learnFromRatings = on),
                ),
                if (_learnFromRatings) ...[
                  const SizedBox(height: 8),
                  const Text(
                    'What your ratings add to the prompt',
                    style: TextStyle(fontWeight: FontWeight.w600),
                  ),
                  const SizedBox(height: 8),
                  Container(
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: AppColors.surface,
                      borderRadius: AppRadius.mdAll,
                      border: Border.all(color: AppColors.outline),
                    ),
                    child: SelectableText(
                      _saved.preview.isEmpty
                          ? 'Nothing yet. Rate questions to teach the generator what you like.'
                          : _saved.preview,
                      style: TextStyle(
                        fontFamily: _saved.preview.isEmpty ? null : 'monospace',
                        fontSize: 12,
                        color: _saved.preview.isEmpty
                            ? AppColors.textSecondary
                            : AppColors.textPrimary,
                      ),
                    ),
                  ),
                ],
                const SizedBox(height: 16),
                Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    TextButton.icon(
                      onPressed: _clearLearned,
                      icon: const Icon(Icons.restart_alt),
                      label: const Text('Clear learned feedback'),
                      style: TextButton.styleFrom(
                        foregroundColor: AppColors.error,
                      ),
                    ),
                    ElevatedButton(
                      onPressed: _isSaving || !_changed || _tooLong
                          ? null
                          : _save,
                      child: const Text('Save'),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
