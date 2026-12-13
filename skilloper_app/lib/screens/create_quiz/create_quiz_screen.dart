import 'dart:async';

import 'package:material_ui/material_ui.dart';
import '../../constants/limits.dart';
import '../../models/collection.dart';
import '../../models/draft_quiz.dart';
import '../../models/generation.dart';
import '../../models/quiz.dart';
import '../../services/api_service.dart';
import '../../services/auth_service.dart';
import '../../theme/app_colors.dart';
import '../../theme/app_icons.dart';
import '../../utils/date_formatter.dart';
import '../../utils/snackbar_helper.dart';
import '../../widgets/collection_picker.dart';
import '../../widgets/rating_reasons_dialog.dart';
import '../../widgets/slider_number_field.dart';
import 'generation_dialogs.dart';
import 'question_editor_dialog.dart';
import 'study_notes_step.dart';

enum WizardStep {
  details('Details'),
  studyNotes('Study Notes'),
  questions('Questions'),
  review('Review');

  final String label;
  const WizardStep(this.label);
}

class CreateQuizScreen extends StatefulWidget {
  /// Optional quiz to edit. If null, creates a new quiz.
  final Quiz? quiz;

  /// Pre-filled Draft in create mode (import or generation).
  final DraftQuiz? initialDraft;

  /// Step to open on, when it exists in this wizard.
  final WizardStep initialStep;

  /// Adds the Study Notes step for generating a new quiz.
  final bool generate;

  const CreateQuizScreen({
    super.key,
    this.quiz,
    this.initialDraft,
    this.initialStep = WizardStep.details,
    this.generate = false,
  });

  @override
  State<CreateQuizScreen> createState() => _CreateQuizScreenState();
}

class _CreateQuizScreenState extends State<CreateQuizScreen> {
  late final DraftQuiz _draft;
  final _titleController = TextEditingController();
  final _descController = TextEditingController();
  final _studyNotesController = TextEditingController();
  final _focusController = TextEditingController();
  final ApiService _apiService = ApiService();

  late final List<WizardStep> _steps;
  int _currentStep = 0;
  bool _isSubmitting = false;
  bool _isGenerating = false;
  bool _needsFixingOnly = false;
  int _questionCount = GenerationLimits.defaultQuestions;
  List<FlatCollectionItem> _collections = [];

  bool get _isEditMode => _draft.isEditMode;
  WizardStep get _step => _steps[_currentStep];
  bool get _generationAvailable =>
      AuthService().currentUser?.generationAvailable ?? false;

  @override
  void initState() {
    super.initState();
    _draft = widget.initialDraft ?? DraftQuiz();
    if (widget.quiz != null) {
      _draft.loadFromQuiz(widget.quiz!);
    }
    _titleController.text = _draft.title;
    _descController.text = _draft.description;
    _steps = [
      WizardStep.details,
      if (widget.generate) WizardStep.studyNotes,
      WizardStep.questions,
      WizardStep.review,
    ];
    _currentStep = _steps.indexOf(widget.initialStep).clamp(0, _steps.length);
    if (!_isEditMode) _loadCollections();
  }

  Future<void> _loadCollections() async {
    try {
      final collections = await _apiService.getCollectionsFlat();
      if (mounted) setState(() => _collections = collections);
    } on Exception {
      // The picker is optional; it still offers creating a collection.
    }
  }

  @override
  void dispose() {
    _titleController.dispose();
    _descController.dispose();
    _studyNotesController.dispose();
    _focusController.dispose();
    super.dispose();
  }

  void _goToStep(int step) {
    setState(() {
      _currentStep = step;
    });
  }

  void _nextStep() {
    if (_currentStep < _steps.length - 1) {
      setState(() {
        _currentStep++;
      });
    }
  }

  void _prevStep() {
    if (_currentStep > 0) {
      setState(() {
        _currentStep--;
      });
    }
  }

  bool _canProceed() {
    switch (_step) {
      case WizardStep.details:
        return _titleController.text.trim().isNotEmpty;
      case WizardStep.studyNotes:
        return _draft.questions.isNotEmpty && !_isGenerating;
      case WizardStep.questions:
        return _draft.questions.isNotEmpty &&
            _draft.questions.every((q) => q.isValid);
      case WizardStep.review:
        return _draft.isValid;
    }
  }

  Future<void> _generateNewQuiz() async {
    setState(() => _isGenerating = true);
    try {
      final started = await _apiService.startGeneration({
        'kind': GenerationKind.newQuiz,
        'title': _draft.title,
        'description': _draft.description,
        'type': _draft.type,
        'study_notes': _studyNotesController.text,
        'question_count': _questionCount,
        'max_options': _draft.maxOptions,
        if (_focusController.text.trim().isNotEmpty)
          'focus': _focusController.text.trim(),
      });
      final generation = await _apiService.waitForGeneration(started.id);
      if (!mounted) return;
      if (!generation.isCompleted) {
        showErrorSnackBar(
          context,
          generation.error ?? 'Generation failed, please try again',
        );
        return;
      }
      final previousId = _draft.generationId;
      setState(() {
        _draft.setGeneratedQuestions(generation.draftQuestions);
        _draft.generationId = generation.id;
        _currentStep = _steps.indexOf(WizardStep.questions);
      });
      _showGenerationNotices(generation);
      if (previousId != null) unawaited(_discardGeneration(previousId));
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isGenerating = false);
    }
  }

  Future<void> _discardGeneration(int id) async {
    try {
      await _apiService.discardGeneration(id);
    } on Exception {
      // Left over, it is offered again on the next Generate.
    }
  }

  void _showGenerationNotices(Generation generation) {
    final notices = [
      if (generation.droppedCount > 0)
        '${generation.droppedCount} generated question(s) were invalid and dropped.',
      if (generation.imagesStripped)
        'Images were removed from your Study Notes; only text was used.',
    ];
    if (notices.isNotEmpty) showWarningSnackBar(context, notices.join(' '));
  }

  /// The Study Notes for a follow-up: those in memory, or asked for once and kept until the wizard closes.
  Future<String?> _studyNotesForFollowUp() async {
    if (studyNotesUsable(_studyNotesController.text)) {
      return _studyNotesController.text;
    }
    final notes = await showStudyNotesDialog(context);
    if (notes != null && mounted) {
      setState(() => _studyNotesController.text = notes);
    }
    return notes;
  }

  Future<void> _changeStudyNotes() async {
    final notes = await showStudyNotesDialog(
      context,
      initial: _studyNotesController.text,
    );
    if (notes != null && mounted) {
      setState(() => _studyNotesController.text = notes);
    }
  }

  Future<void> _generateMore() async {
    final studyNotes = await _studyNotesForFollowUp();
    if (studyNotes == null || !mounted) return;
    GenerationQuota? quota;
    try {
      quota = await _apiService.getGenerationQuota();
    } on Exception {
      // The server still enforces the quota when generating.
    }
    if (!mounted) return;
    final request = await showGenerateMoreDialog(context, quota: quota);
    if (request == null || !mounted) return;
    final generation = await runGenerationWithProgress(
      context,
      _draft.generateMoreRequest(
        studyNotes: studyNotes,
        count: request.count,
        focus: request.focus,
      ),
      message: 'Generating ${request.count} more questions…',
    );
    if (generation == null || !mounted) return;
    setState(() => _draft.mergeGeneratedQuestions(generation.draftQuestions));
    showSuccessSnackBar(
      context,
      'Added ${generation.draftQuestions.length} new questions. Review them, then save.',
    );
  }

  Future<void> _regenerateQuestion(int index) async {
    final reason = await showRegenerateDialog(context, _draft.questions[index]);
    if (reason == null || !mounted) return;
    final studyNotes = await _studyNotesForFollowUp();
    if (studyNotes == null || !mounted) return;
    final generation = await runGenerationWithProgress(
      context,
      _draft.regenerateRequest(index, studyNotes: studyNotes, reason: reason),
      message: 'Regenerating question ${index + 1}…',
    );
    if (generation == null || generation.draftQuestions.isEmpty || !mounted) {
      return;
    }
    setState(
      () => _draft.replaceQuestion(
        index,
        generation.draftQuestions.first as Map<String, dynamic>,
      ),
    );
  }

  Future<void> _submitQuiz() async {
    if (!_draft.isValid || _isSubmitting) return;

    setState(() {
      _isSubmitting = true;
    });

    try {
      if (_isEditMode) {
        await _apiService.updateQuiz(_draft.id!, _draft.toJson());
      } else {
        await _apiService.createQuiz(_draft.toJson());
      }

      if (mounted) {
        _showSuccessDialog();
      }
    } on Exception catch (e) {
      if (mounted) {
        showErrorSnackBar(context, formatErrorMessage(e.toString()));
      }
    } finally {
      if (mounted) {
        setState(() {
          _isSubmitting = false;
        });
      }
    }
  }

  void _showSuccessDialog() {
    final isEdit = _isEditMode;
    final screenNavigator = Navigator.of(context);
    showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (BuildContext dialogContext) {
        final dialogNavigator = Navigator.of(dialogContext);
        return AlertDialog(
          shape: const RoundedRectangleBorder(borderRadius: AppRadius.lgAll),
          title: Row(
            children: [
              const Icon(
                Icons.check_circle,
                color: AppColors.success,
                size: AppIconSizes.xxxl,
              ),
              const SizedBox(width: 12),
              Flexible(
                child: Text(
                  isEdit ? 'Quiz Updated!' : 'Quiz Created!',
                  style: const TextStyle(
                    fontSize: 20,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ],
          ),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                isEdit
                    ? 'Successfully updated quiz:'
                    : 'Successfully created quiz:',
                style: const TextStyle(
                  fontSize: 14,
                  color: AppColors.textSecondary,
                ),
              ),
              const SizedBox(height: 16),
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: AppColors.successContainer,
                  borderRadius: AppRadius.smAll,
                  border: Border.all(
                    color: AppColors.success.withValues(alpha: 0.3),
                  ),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      _draft.title,
                      style: const TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (_draft.description.isNotEmpty) ...[
                      const SizedBox(height: 4),
                      Text(
                        _draft.description,
                        style: const TextStyle(
                          fontSize: 14,
                          color: AppColors.textSecondary,
                        ),
                      ),
                    ],
                    const SizedBox(height: 8),
                    Row(
                      children: [
                        const Icon(
                          Icons.quiz,
                          size: AppIconSizes.sm,
                          color: AppColors.textTertiary,
                        ),
                        const SizedBox(width: 4),
                        Text(
                          '${_draft.questions.length} questions',
                          style: const TextStyle(
                            fontSize: 14,
                            color: AppColors.textTertiary,
                          ),
                        ),
                        const SizedBox(width: 16),
                        Text(
                          _draft.type.toUpperCase(),
                          style: const TextStyle(
                            fontSize: 14,
                            color: AppColors.textTertiary,
                            fontWeight: FontWeight.w500,
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ],
          ),
          actions: [
            if (!isEdit)
              TextButton(
                onPressed: () {
                  dialogNavigator.pop();
                  _draft.clear();
                  _titleController.clear();
                  _descController.clear();
                  _studyNotesController.clear();
                  _focusController.clear();
                  setState(() {
                    _currentStep = 0;
                  });
                },
                child: const Text('Create Another'),
              ),
            ElevatedButton(
              onPressed: () {
                dialogNavigator.pop();
                screenNavigator.pop();
              },
              child: Text(isEdit ? 'Done' : 'View Quizzes'),
            ),
          ],
        );
      },
    );
  }

  void _addQuestion() {
    showDialog<void>(
      context: context,
      builder: (context) => QuestionEditorDialog(
        maxOptions: _draft.maxOptions,
        onSave: (question) {
          setState(() {
            _draft.questions.add(question);
          });
        },
      ),
    );
  }

  void _editQuestion(int index) {
    showDialog<void>(
      context: context,
      builder: (context) => QuestionEditorDialog(
        question: _draft.questions[index],
        maxOptions: _draft.maxOptions,
        onSave: (question) {
          setState(() {
            _draft.updateQuestion(index, question);
          });
        },
      ),
    );
  }

  void _deleteQuestion(int index) {
    showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete Question?'),
        content: const Text('Are you sure you want to delete this question?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () {
              setState(() {
                _draft.removeQuestion(index);
              });
              Navigator.pop(context);
            },
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) _showExitConfirmation();
      },
      child: _buildScaffold(context),
    );
  }

  Widget _buildScaffold(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(_isEditMode ? 'Edit Quiz' : 'Create Quiz'),
        leading: IconButton(
          icon: const Icon(Icons.close),
          onPressed: () => Navigator.maybePop(context),
        ),
      ),
      body: Column(
        children: [
          Expanded(
            child: CustomScrollView(
              slivers: [
                SliverPersistentHeader(
                  floating: true,
                  delegate: _StepIndicatorDelegate(
                    labels: _steps.map((s) => s.label).toList(),
                    currentStep: _currentStep,
                    onStepTap: _isGenerating ? (_) {} : _goToStep,
                  ),
                ),
                SliverPadding(
                  padding: const EdgeInsets.all(AppSpacing.lg),
                  sliver: SliverToBoxAdapter(child: _buildStepContent()),
                ),
              ],
            ),
          ),
          _buildNavigationBar(),
        ],
      ),
    );
  }

  Widget _buildStepContent() {
    switch (_step) {
      case WizardStep.details:
        return _buildDetailsStep();
      case WizardStep.studyNotes:
        return StudyNotesStep(
          studyNotesController: _studyNotesController,
          focusController: _focusController,
          questionCount: _questionCount,
          onQuestionCountChanged: (v) => setState(() => _questionCount = v),
          onGenerate: _generateNewQuiz,
          isGenerating: _isGenerating,
          generatedCount: _draft.generationId != null
              ? _draft.questions.length
              : 0,
        );
      case WizardStep.questions:
        return _buildQuestionsStep();
      case WizardStep.review:
        return _buildReviewStep();
    }
  }

  Future<FlatCollectionItem?> _createCollection(String name) async {
    try {
      final created = await _apiService.createCollection({'name': name});
      final item = FlatCollectionItem(
        id: created.id,
        name: created.name,
        fullPath: created.name,
      );
      if (mounted) setState(() => _collections = [..._collections, item]);
      return item;
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
      return null;
    }
  }

  Widget _buildDetailsStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Quiz Details',
          style: TextStyle(fontSize: 24, fontWeight: FontWeight.w700),
        ),
        const SizedBox(height: 8),
        const Text(
          'Enter basic information about your quiz',
          style: TextStyle(color: AppColors.textSecondary),
        ),
        const SizedBox(height: 24),

        // Title
        TextField(
          controller: _titleController,
          decoration: const InputDecoration(
            labelText: 'Title *',
            hintText: 'Enter quiz title',
            border: OutlineInputBorder(),
          ),
          onChanged: (v) {
            _draft.title = v;
            setState(() {});
          },
        ),
        const SizedBox(height: 16),

        // Description
        TextField(
          controller: _descController,
          decoration: const InputDecoration(
            labelText: 'Description (optional)',
            hintText: 'What this quiz covers',
            border: OutlineInputBorder(),
          ),
          maxLines: 3,
          onChanged: (v) {
            _draft.description = v;
          },
        ),
        if (!_isEditMode) ...[
          const SizedBox(height: 16),
          CollectionPicker(
            collections: _collections,
            selectedId: _draft.collectionId,
            onChanged: (v) => setState(() => _draft.collectionId = v),
            onCreate: _createCollection,
          ),
        ],
        const SizedBox(height: 24),

        // Type
        const Text('Quiz Type', style: TextStyle(fontWeight: FontWeight.w600)),
        const SizedBox(height: 8),
        Row(
          children: [
            Expanded(
              child: _TypeCard(
                title: 'Practice',
                description: 'Show answers after each question',
                isExamMode: false,
                isSelected: _draft.type == 'practice',
                onTap: () => setState(() => _draft.type = 'practice'),
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: _TypeCard(
                title: 'Exam',
                description: 'Show results only at the end',
                isExamMode: true,
                isSelected: _draft.type == 'exam',
                onTap: () => setState(() => _draft.type = 'exam'),
              ),
            ),
          ],
        ),
        const SizedBox(height: 24),

        // Max options
        const Text(
          'Max Options per Question',
          style: TextStyle(fontWeight: FontWeight.w600),
        ),
        const SizedBox(height: 8),
        const Text(
          'How many answer options each question can have (2-8). Generated questions aim for this many',
          style: TextStyle(fontSize: 12, color: AppColors.textSecondary),
        ),
        const SizedBox(height: 12),
        SliderNumberField(
          value: _draft.maxOptions,
          min: 2,
          max: 8,
          onChanged: (value) => setState(() => _draft.maxOptions = value),
        ),
      ],
    );
  }

  Widget _buildQuestionsStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  'Questions',
                  style: TextStyle(fontSize: 24, fontWeight: FontWeight.w700),
                ),
                const SizedBox(height: 4),
                Text(
                  '${_draft.validQuestionCount} of ${_draft.questions.length} questions valid',
                  style: const TextStyle(color: AppColors.textSecondary),
                ),
              ],
            ),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                if (_generationAvailable &&
                    studyNotesUsable(_studyNotesController.text))
                  TextButton.icon(
                    onPressed: _changeStudyNotes,
                    icon: const Icon(Icons.edit_note),
                    label: const Text('Change notes'),
                  ),
                if (_generationAvailable)
                  OutlinedButton.icon(
                    onPressed: _generateMore,
                    icon: const Icon(Icons.auto_awesome),
                    label: const Text('Generate more'),
                  ),
                ElevatedButton.icon(
                  onPressed: _addQuestion,
                  icon: const Icon(Icons.add),
                  label: const Text('Add Question'),
                ),
              ],
            ),
          ],
        ),
        const SizedBox(height: 16),

        if (_draft.questions.isEmpty)
          Container(
            padding: const EdgeInsets.all(32),
            decoration: BoxDecoration(
              border: Border.all(color: AppColors.outline),
              borderRadius: AppRadius.mdAll,
            ),
            child: const Center(
              child: Column(
                children: [
                  Icon(
                    Icons.quiz_outlined,
                    size: 48,
                    color: AppColors.textDisabled,
                  ),
                  SizedBox(height: 12),
                  Text('No questions yet', style: TextStyle(fontSize: 16)),
                  SizedBox(height: 4),
                  Text(
                    'Add your first question to get started',
                    style: TextStyle(color: AppColors.textSecondary),
                  ),
                ],
              ),
            ),
          )
        else ...[
          if (_draft.needsFixingCount > 0) ...[
            FilterChip(
              avatar: const Icon(Icons.thumb_down_outlined, size: 16),
              label: Text('Needs fixing (${_draft.needsFixingCount})'),
              selected: _needsFixingOnly,
              onSelected: (on) => setState(() => _needsFixingOnly = on),
            ),
            const SizedBox(height: 8),
          ],
          if (_needsFixingOnly && _draft.needsFixingCount > 0)
            Column(
              children: [
                for (var i = 0; i < _draft.questions.length; i++)
                  if (_draft.questions[i].needsFixing) _questionCard(i),
              ],
            )
          else
            ReorderableListView.builder(
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              itemCount: _draft.questions.length,
              onReorderItem: (oldIndex, newIndex) {
                setState(() {
                  final q = _draft.questions.removeAt(oldIndex);
                  _draft.questions.insert(newIndex, q);
                });
              },
              itemBuilder: (context, index) => _questionCard(index),
            ),
        ],
      ],
    );
  }

  Widget _questionCard(int index) {
    final q = _draft.questions[index];
    return _QuestionCard(
      // Use object identity for stable keys during reordering
      key: ValueKey(identityHashCode(q)),
      index: index,
      question: q,
      onEdit: () => _editQuestion(index),
      onDelete: () => _deleteQuestion(index),
      onRegenerate: _generationAvailable
          ? () => _regenerateQuestion(index)
          : null,
      onRate: (rating) => _rateQuestion(q, rating),
    );
  }

  /// Tapping the filled thumb removes the Rating; a thumbs down asks for its reasons.
  Future<void> _rateQuestion(DraftQuestion q, String rating) async {
    if (q.rating == rating) {
      setState(() => q.setRating(null));
      return;
    }
    if (rating == 'up') {
      setState(() => q.setRating('up'));
      return;
    }
    final feedback = await showRatingReasonsDialog(context);
    if (feedback == null || !mounted) return;
    setState(() => q.setRating('down', feedback));
  }

  Widget _buildReviewStep() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Review & Submit',
          style: TextStyle(fontSize: 24, fontWeight: FontWeight.w700),
        ),
        const SizedBox(height: 8),
        const Text(
          'Review your quiz before submitting',
          style: TextStyle(color: AppColors.textSecondary),
        ),
        const SizedBox(height: 24),

        // Summary card
        Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: AppColors.surface,
            borderRadius: AppRadius.mdAll,
            border: Border.all(color: AppColors.primary),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                _draft.type.toUpperCase(),
                style: const TextStyle(
                  color: AppColors.primary,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 12),
              Text(
                _draft.title.isEmpty ? 'Untitled Quiz' : _draft.title,
                style: const TextStyle(
                  fontSize: 20,
                  fontWeight: FontWeight.w700,
                ),
              ),
              if (_draft.description.isNotEmpty) ...[
                const SizedBox(height: 4),
                Text(
                  _draft.description,
                  style: const TextStyle(color: AppColors.textSecondary),
                ),
              ],
              const SizedBox(height: 12),
              Row(
                children: [
                  const Icon(
                    Icons.quiz,
                    size: AppIconSizes.sm,
                    color: AppColors.textTertiary,
                  ),
                  const SizedBox(width: 4),
                  Text(
                    '${_draft.questions.length} questions',
                    style: const TextStyle(color: AppColors.textTertiary),
                  ),
                ],
              ),
            ],
          ),
        ),
        const SizedBox(height: 24),

        // Questions preview
        const Text(
          'Questions Preview',
          style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
        ),
        const SizedBox(height: 12),

        ...List.generate(_draft.questions.length, (index) {
          final q = _draft.questions[index];
          final nonEmptyOptions = q.options
              .asMap()
              .entries
              .where((e) => e.value.trim().isNotEmpty)
              .toList();

          return Container(
            margin: const EdgeInsets.only(bottom: 12),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: AppColors.surfaceWhite,
              borderRadius: AppRadius.smAll,
              border: Border.all(color: AppColors.outline),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                // Question header
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Container(
                      width: 24,
                      height: 24,
                      decoration: BoxDecoration(
                        color: AppColors.primary.withValues(alpha: 0.1),
                        borderRadius: AppRadius.xsAll,
                      ),
                      child: Center(
                        child: Text(
                          '${index + 1}',
                          style: const TextStyle(
                            color: AppColors.primary,
                            fontWeight: FontWeight.w600,
                            fontSize: 12,
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            q.question,
                            style: const TextStyle(fontWeight: FontWeight.w500),
                          ),
                          const SizedBox(height: 4),
                          Text(
                            '${nonEmptyOptions.length} options • ${q.isMultipleChoice ? "Multiple choice" : "Single choice"}',
                            style: const TextStyle(
                              fontSize: 12,
                              color: AppColors.textTertiary,
                            ),
                          ),
                        ],
                      ),
                    ),
                    Tooltip(
                      message: q.validationError ?? 'Valid',
                      child: Icon(
                        q.isValid ? Icons.check_circle : Icons.warning,
                        size: AppIconSizes.lg,
                        color: q.isValid
                            ? AppColors.success
                            : AppColors.warning,
                      ),
                    ),
                  ],
                ),

                // Options list
                if (nonEmptyOptions.isNotEmpty) ...[
                  const SizedBox(height: 12),
                  ...nonEmptyOptions.map((entry) {
                    final optIndex = entry.key;
                    final optText = entry.value;
                    final isCorrect = q.correctAnswers.contains(optIndex + 1);

                    return Padding(
                      padding: const EdgeInsets.only(bottom: 4),
                      child: Row(
                        children: [
                          Container(
                            width: 18,
                            height: 18,
                            margin: const EdgeInsets.only(left: 36),
                            decoration: BoxDecoration(
                              shape: q.isMultipleChoice
                                  ? BoxShape.rectangle
                                  : BoxShape.circle,
                              borderRadius: q.isMultipleChoice
                                  ? BorderRadius.circular(AppRadius.xs)
                                  : null,
                              color: isCorrect
                                  ? AppColors.success.withValues(alpha: 0.2)
                                  : AppColors.surface,
                              border: Border.all(
                                color: isCorrect
                                    ? AppColors.success
                                    : AppColors.textDisabled,
                                width: 1.5,
                              ),
                            ),
                            child: isCorrect
                                ? const Icon(
                                    Icons.check,
                                    size: 12,
                                    color: AppColors.success,
                                  )
                                : null,
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              optText,
                              style: TextStyle(
                                fontSize: 13,
                                color: isCorrect
                                    ? AppColors.success
                                    : AppColors.textSecondary,
                                fontWeight: isCorrect
                                    ? FontWeight.w500
                                    : FontWeight.normal,
                              ),
                            ),
                          ),
                        ],
                      ),
                    );
                  }),
                ],

                // Code snippet indicator
                if (q.code.isNotEmpty) ...[
                  const SizedBox(height: 8),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 4,
                    ),
                    margin: const EdgeInsets.only(left: 36),
                    decoration: const BoxDecoration(
                      color: AppColors.codeBackground,
                      borderRadius: AppRadius.xsAll,
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const Icon(
                          Icons.code,
                          size: AppIconSizes.xs,
                          color: AppColors.textTertiary,
                        ),
                        const SizedBox(width: 4),
                        Text(
                          q.language.isNotEmpty ? q.language : 'Code snippet',
                          style: const TextStyle(
                            fontSize: 11,
                            color: AppColors.textTertiary,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ],
            ),
          );
        }),

        // Validation warnings
        if (!_draft.isValid) ...[
          const SizedBox(height: 16),
          Container(
            padding: const EdgeInsets.all(12),
            decoration: const BoxDecoration(
              color: AppColors.warningContainer,
              borderRadius: AppRadius.smAll,
            ),
            child: Row(
              children: [
                const Icon(Icons.warning, color: AppColors.warning),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    _getValidationMessage(),
                    style: const TextStyle(color: AppColors.onWarningContainer),
                  ),
                ),
              ],
            ),
          ),
        ],
      ],
    );
  }

  String _getValidationMessage() {
    if (_draft.title.isEmpty) return 'Please enter a quiz title';
    if (_draft.questions.isEmpty) return 'Please add at least one question';
    final invalidCount = _draft.questions.where((q) => !q.isValid).length;
    if (invalidCount > 0) {
      return '$invalidCount question(s) need to be completed';
    }
    return 'Please complete all required fields';
  }

  Widget _buildNavigationBar() {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: const BoxDecoration(
        color: AppColors.surfaceWhite,
        border: Border(top: BorderSide(color: AppColors.outline)),
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          if (_currentStep > 0)
            TextButton.icon(
              onPressed: _prevStep,
              icon: const Icon(Icons.arrow_back),
              label: const Text('Back'),
            )
          else
            const SizedBox.shrink(),
          if (_currentStep < _steps.length - 1)
            ElevatedButton(
              onPressed: _canProceed() ? _nextStep : null,
              child: const Text('Continue'),
            )
          else
            ElevatedButton(
              onPressed: _draft.isValid && !_isSubmitting ? _submitQuiz : null,
              child: _isSubmitting
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: AppColors.textOnPrimary,
                      ),
                    )
                  : Text(_isEditMode ? 'Save Changes' : 'Create Quiz'),
            ),
        ],
      ),
    );
  }

  bool get _hasUnsavedWork =>
      _draft.title.isNotEmpty ||
      _draft.questions.isNotEmpty ||
      _studyNotesController.text.trim().isNotEmpty;

  void _showExitConfirmation() {
    if (!_hasUnsavedWork) {
      Navigator.pop(context);
      return;
    }
    final generationId = _isEditMode ? null : _draft.generationId;
    if (generationId != null) {
      _showLeaveGenerationDialog(generationId);
      return;
    }

    showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Discard Changes?'),
        content: const Text(
          'You have unsaved changes. Are you sure you want to leave?',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(context);
              Navigator.pop(context);
            },
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Discard'),
          ),
        ],
      ),
    );
  }

  void _showLeaveGenerationDialog(int generationId) {
    final screenNavigator = Navigator.of(context);
    showDialog<void>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Leave generated quiz?'),
        content: const Text(
          'Keep the generated questions to resume later, or discard them? '
          'Edits made here are not kept.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(dialogContext);
              unawaited(_discardGeneration(generationId));
              screenNavigator.pop();
            },
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Discard'),
          ),
          ElevatedButton(
            onPressed: () {
              Navigator.pop(dialogContext);
              screenNavigator.pop();
            },
            child: const Text('Keep for later'),
          ),
        ],
      ),
    );
  }
}

class _TypeCard extends StatelessWidget {
  final String title;
  final String description;
  final bool isExamMode;
  final bool isSelected;
  final VoidCallback onTap;

  const _TypeCard({
    required this.title,
    required this.description,
    required this.isExamMode,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: isSelected
              ? AppColors.primary.withValues(alpha: 0.1)
              : AppColors.surfaceWhite,
          borderRadius: AppRadius.mdAll,
          border: Border.all(
            color: isSelected ? AppColors.primary : AppColors.outline,
            width: isSelected ? 2 : 1,
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              style: TextStyle(
                fontWeight: FontWeight.w600,
                color: isSelected ? AppColors.primary : AppColors.textPrimary,
              ),
            ),
            const SizedBox(height: 4),
            Text(
              description,
              style: const TextStyle(
                fontSize: 12,
                color: AppColors.textSecondary,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _QuestionCard extends StatelessWidget {
  final int index;
  final DraftQuestion question;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  final VoidCallback? onRegenerate;
  final ValueChanged<String> onRate;

  const _QuestionCard({
    required this.index,
    required this.question,
    required this.onEdit,
    required this.onDelete,
    required this.onRate,
    this.onRegenerate,
    super.key,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: Container(
          width: 32,
          height: 32,
          decoration: BoxDecoration(
            color: question.isValid
                ? AppColors.primary.withValues(alpha: 0.1)
                : AppColors.warning.withValues(alpha: 0.1),
            borderRadius: AppRadius.xsAll,
          ),
          child: Center(
            child: Text(
              '${index + 1}',
              style: TextStyle(
                color: question.isValid ? AppColors.primary : AppColors.warning,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ),
        title: Row(
          children: [
            if (question.isNew)
              const _Badge(label: 'new', color: AppColors.info)
            else if (question.isReplaced)
              const _Badge(label: 'replaced', color: AppColors.warning),
            Expanded(
              child: Text(
                question.question.isEmpty
                    ? 'Untitled Question'
                    : question.question,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
        ),
        subtitle: Row(
          children: [
            Flexible(
              child: Text(
                '${question.options.where((o) => o.isNotEmpty).length} options • ${question.isMultipleChoice ? "Multiple" : "Single"} choice',
                style: const TextStyle(
                  fontSize: 12,
                  color: AppColors.textTertiary,
                ),
              ),
            ),
            _RatingButtons(question: question, onRate: onRate),
          ],
        ),
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (!question.isValid)
              Tooltip(
                message: question.validationError ?? 'Invalid',
                child: const Icon(
                  Icons.warning,
                  color: AppColors.warning,
                  size: AppIconSizes.lg,
                ),
              ),
            if (onRegenerate != null)
              IconButton(
                tooltip: 'Regenerate',
                icon: const Icon(Icons.autorenew, size: AppIconSizes.lg),
                onPressed: onRegenerate,
              ),
            IconButton(
              icon: const Icon(Icons.edit_outlined, size: AppIconSizes.lg),
              onPressed: onEdit,
            ),
            IconButton(
              icon: const Icon(
                Icons.delete_outline,
                size: AppIconSizes.lg,
                color: AppColors.error,
              ),
              onPressed: onDelete,
            ),
            const Icon(Icons.drag_handle),
          ],
        ),
      ),
    );
  }
}

class _Badge extends StatelessWidget {
  final String label;
  final Color color;

  const _Badge({required this.label, required this.color});

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(right: 8),
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: AppRadius.xsAll,
        border: Border.all(color: color.withValues(alpha: 0.5)),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11,
          color: color,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}

class _RatingButtons extends StatelessWidget {
  final DraftQuestion question;
  final ValueChanged<String> onRate;

  const _RatingButtons({required this.question, required this.onRate});

  @override
  Widget build(BuildContext context) {
    final isUp = question.rating == 'up';
    final isDown = question.needsFixing;
    final description = question.ratingDescription;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        IconButton(
          visualDensity: VisualDensity.compact,
          tooltip: isUp ? 'Remove thumbs up' : 'Good question',
          onPressed: () => onRate('up'),
          icon: Icon(
            isUp ? Icons.thumb_up : Icons.thumb_up_outlined,
            size: AppIconSizes.sm,
            color: isUp ? AppColors.success : AppColors.textTertiary,
          ),
        ),
        IconButton(
          visualDensity: VisualDensity.compact,
          tooltip: isDown
              ? 'Needs a fix${description.isNotEmpty ? ': $description' : ''}. Click to remove'
              : 'Needs a fix',
          onPressed: () => onRate('down'),
          icon: Icon(
            isDown ? Icons.thumb_down : Icons.thumb_down_outlined,
            size: AppIconSizes.sm,
            color: isDown ? AppColors.error : AppColors.textTertiary,
          ),
        ),
      ],
    );
  }
}

class _StepIndicatorDelegate extends SliverPersistentHeaderDelegate {
  final List<String> labels;
  final int currentStep;
  final void Function(int) onStepTap;

  _StepIndicatorDelegate({
    required this.labels,
    required this.currentStep,
    required this.onStepTap,
  });

  double _calculateHeight() {
    const verticalPadding = AppSpacing.lg * 2;
    const circleHeight = 32.0;
    const labelGap = AppSpacing.xs;
    const labelHeight = 20.0;
    const borderHeight = 1.0;
    return verticalPadding +
        circleHeight +
        labelGap +
        labelHeight +
        borderHeight;
  }

  @override
  double get minExtent => _calculateHeight();

  @override
  double get maxExtent => _calculateHeight();

  @override
  Widget build(
    BuildContext context,
    double shrinkOffset,
    bool overlapsContent,
  ) {
    final height = _calculateHeight();
    return Container(
      height: height,
      padding: const EdgeInsets.symmetric(
        vertical: AppSpacing.lg,
        horizontal: AppSpacing.xl,
      ),
      decoration: BoxDecoration(
        color: AppColors.surfaceWhite,
        border: const Border(bottom: BorderSide(color: AppColors.outline)),
        boxShadow: overlapsContent
            ? [
                BoxShadow(
                  color: Colors.black.withValues(alpha: 0.05),
                  blurRadius: 4,
                  offset: const Offset(0, 2),
                ),
              ]
            : null,
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final showLabels = constraints.maxWidth > 280;
          return Row(
            children: [
              for (var i = 0; i < labels.length; i++) ...[
                if (i > 0) _buildStepLine(i - 1, showLabels),
                _buildStepCircle(i, labels[i], showLabels),
              ],
            ],
          );
        },
      ),
    );
  }

  Widget _buildStepCircle(int step, String label, bool showLabel) {
    final isActive = currentStep >= step;
    final isCurrent = currentStep == step;

    return Expanded(
      child: GestureDetector(
        onTap: step <= currentStep ? () => onStepTap(step) : null,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 32,
              height: 32,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: isActive ? AppColors.primary : AppColors.outline,
                border: isCurrent
                    ? Border.all(color: AppColors.primary, width: 3)
                    : null,
              ),
              child: Center(
                child: isActive && !isCurrent
                    ? const Icon(
                        Icons.check,
                        color: AppColors.textOnPrimary,
                        size: AppIconSizes.md,
                      )
                    : Text(
                        '${step + 1}',
                        style: TextStyle(
                          color: isActive
                              ? AppColors.textOnPrimary
                              : AppColors.textDisabled,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
              ),
            ),
            if (showLabel) ...[
              const SizedBox(height: AppSpacing.xs),
              Text(
                label,
                style: TextStyle(
                  fontSize: 12,
                  color: isActive
                      ? AppColors.textPrimary
                      : AppColors.textTertiary,
                  fontWeight: isCurrent ? FontWeight.w600 : FontWeight.normal,
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildStepLine(int afterStep, bool showLabels) {
    final isActive = currentStep > afterStep;
    final bottomMargin = showLabels ? AppSpacing.xl : 0.0;
    return Expanded(
      child: Container(
        height: 2,
        margin: EdgeInsets.only(bottom: bottomMargin),
        color: isActive ? AppColors.primary : AppColors.outline,
      ),
    );
  }

  @override
  bool shouldRebuild(_StepIndicatorDelegate oldDelegate) {
    return currentStep != oldDelegate.currentStep ||
        labels.length != oldDelegate.labels.length ||
        onStepTap != oldDelegate.onStepTap;
  }
}
