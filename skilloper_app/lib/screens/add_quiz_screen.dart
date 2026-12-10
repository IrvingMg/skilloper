import 'package:material_ui/material_ui.dart';

import '../models/draft_quiz.dart';
import '../models/generation.dart';
import '../services/api_service.dart';
import '../services/auth_service.dart';
import '../theme/app_colors.dart';
import '../theme/app_icons.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';
import '../widgets/floating_page_header.dart';
import 'create_quiz/create_quiz_screen.dart';
import 'import_screen.dart';

class AddQuizScreen extends StatefulWidget {
  const AddQuizScreen({super.key});

  @override
  State<AddQuizScreen> createState() => _AddQuizScreenState();
}

enum _ResumeChoice { resume, discard, startNew }

class _AddQuizScreenState extends State<AddQuizScreen> {
  final ApiService _apiService = ApiService();
  User? _user = AuthService().currentUser;

  @override
  void initState() {
    super.initState();
    _refreshAccess();
  }

  Future<void> _refreshAccess() async {
    try {
      final user = await _apiService.refreshCurrentUser();
      if (mounted) setState(() => _user = user);
    } on Exception {
      // Keep the cached value; the server checks access anyway.
    }
  }

  List<Widget> _optionCards(BuildContext context) {
    return [
      _OptionCard(
        icon: Icons.edit_note,
        title: 'Build',
        description: 'Build questions one at a time with the wizard',
        color: AppColors.primary,
        onTap: () => _open(const CreateQuizScreen()),
      ),
      _OptionCard(
        icon: Icons.upload_file,
        title: 'Import',
        description: 'Paste JSON or upload a file, then review it',
        color: AppColors.info,
        onTap: () => _open(const ImportScreen()),
      ),
      // Free users see it as a Premium feature; Premium users don't see it while generation is off.
      if (!(_user?.isPremium ?? false) || _user!.generationAvailable)
        _OptionCard(
          icon: Icons.auto_awesome,
          title: 'Generate',
          description: 'Write questions from your study notes with AI',
          color: AppColors.success,
          onTap: (_user?.generationAvailable ?? false) ? _startGenerate : null,
          disabledNote: 'Premium feature',
        ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: CustomScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          slivers: [
            SliverPersistentHeader(
              floating: true,
              delegate: FloatingPageHeaderDelegate(
                title: 'New Quiz',
                subtitle: 'Build, import or generate from your study notes',
                icon: Icons.add_circle_outline,
              ),
            ),
            SliverPadding(
              padding: const EdgeInsets.only(
                left: AppSpacing.lg,
                right: AppSpacing.lg,
                top: AppSpacing.lg,
              ),
              sliver: SliverLayoutBuilder(
                builder: (context, constraints) {
                  final isWide = constraints.crossAxisExtent > 500;
                  final cards = _optionCards(context);

                  if (isWide) {
                    return SliverFillRemaining(
                      hasScrollBody: false,
                      child: Column(
                        children: [
                          Expanded(
                            child: Row(
                              children: [
                                for (var i = 0; i < cards.length; i++) ...[
                                  if (i > 0)
                                    const SizedBox(width: AppSpacing.lg),
                                  Expanded(child: cards[i]),
                                ],
                              ],
                            ),
                          ),
                          const SizedBox(height: AppSpacing.lg),
                          const _TipBanner(),
                          const SizedBox(height: AppSpacing.lg),
                        ],
                      ),
                    );
                  } else {
                    return SliverList(
                      delegate: SliverChildListDelegate([
                        for (final card in cards) ...[
                          ConstrainedBox(
                            constraints: const BoxConstraints(minHeight: 180),
                            child: card,
                          ),
                          const SizedBox(height: AppSpacing.lg),
                        ],
                        const _TipBanner(),
                        const SizedBox(height: AppSpacing.lg),
                      ]),
                    );
                  }
                },
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _open(Widget screen) {
    Navigator.push(
      context,
      MaterialPageRoute<void>(builder: (context) => screen),
    );
  }

  Future<void> _startGenerate() async {
    Generation? resumable;
    try {
      resumable = await _apiService.findResumableGeneration();
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
      return;
    }
    if (!mounted) return;

    if (resumable == null) {
      _open(const CreateQuizScreen(generate: true));
      return;
    }

    final choice = await showDialog<_ResumeChoice>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Unsaved generated quiz'),
        content: Text(
          'You have ${resumable!.draftQuestions.length} generated questions from '
          '${formatRelativeDate(resumable.createdAt)} that were never saved. '
          'Resume reviewing them, or discard them?',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, _ResumeChoice.discard),
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Discard'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, _ResumeChoice.startNew),
            child: const Text('Start new'),
          ),
          ElevatedButton(
            onPressed: () => Navigator.pop(context, _ResumeChoice.resume),
            child: const Text('Resume'),
          ),
        ],
      ),
    );
    if (!mounted || choice == null) return;

    switch (choice) {
      case _ResumeChoice.resume:
        final draft = DraftQuiz.fromDraftJson(resumable.draft ?? const {})
          ..generationId = resumable.id;
        _open(CreateQuizScreen(initialDraft: draft, generate: true));
      case _ResumeChoice.discard:
        try {
          await _apiService.discardGeneration(resumable.id);
          if (mounted) _open(const CreateQuizScreen(generate: true));
        } on Exception catch (e) {
          if (mounted) {
            showErrorSnackBar(context, formatErrorMessage(e.toString()));
          }
        }
      case _ResumeChoice.startNew:
        _open(const CreateQuizScreen(generate: true));
    }
  }
}

class _OptionCard extends StatelessWidget {
  final IconData icon;
  final String title;
  final String description;
  final Color color;

  /// Null shows the card disabled, with [disabledNote] in place of the arrow.
  final VoidCallback? onTap;
  final String? disabledNote;

  const _OptionCard({
    required this.icon,
    required this.title,
    required this.description,
    required this.color,
    required this.onTap,
    this.disabledNote,
  });

  @override
  Widget build(BuildContext context) {
    final enabled = onTap != null;
    final color = enabled ? this.color : AppColors.textSecondary;
    return Card(
      elevation: 2,
      shape: RoundedRectangleBorder(
        borderRadius: AppRadius.lgAll,
        side: BorderSide(color: color.withValues(alpha: 0.3), width: 2),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: AppRadius.lgAll,
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Container(
                width: 72,
                height: 72,
                decoration: BoxDecoration(
                  color: color.withValues(alpha: 0.1),
                  borderRadius: AppRadius.lgAll,
                ),
                child: Icon(icon, size: 36, color: color),
              ),
              const SizedBox(height: 20),
              Text(
                title,
                style: TextStyle(
                  fontSize: 22,
                  fontWeight: FontWeight.w700,
                  color: color,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                description,
                style: const TextStyle(
                  fontSize: 14,
                  color: AppColors.textSecondary,
                  height: 1.4,
                ),
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 16),
              if (enabled || disabledNote == null)
                Icon(Icons.arrow_forward, color: color, size: AppIconSizes.xxl)
              else
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.lock_outline,
                      color: color,
                      size: AppIconSizes.md,
                    ),
                    const SizedBox(width: 6),
                    Text(
                      disabledNote!,
                      style: TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                        color: color,
                      ),
                    ),
                  ],
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _TipBanner extends StatelessWidget {
  const _TipBanner();

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppColors.primaryContainer.withValues(alpha: 0.5),
        borderRadius: AppRadius.lgAll,
        border: Border.all(color: AppColors.primary.withValues(alpha: 0.3)),
      ),
      child: const Row(
        children: [
          Icon(
            Icons.lightbulb_outline,
            color: AppColors.primary,
            size: AppIconSizes.lg,
          ),
          SizedBox(width: 12),
          Expanded(
            child: Text.rich(
              TextSpan(
                children: [
                  TextSpan(
                    text: 'Tip: ',
                    style: TextStyle(
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary,
                    ),
                  ),
                  TextSpan(
                    text:
                        'Convert your study notes into quizzes using ChatGPT or Claude. Tap Import for instructions.',
                    style: TextStyle(color: AppColors.textSecondary),
                  ),
                ],
              ),
              style: TextStyle(fontSize: 14),
            ),
          ),
        ],
      ),
    );
  }
}
