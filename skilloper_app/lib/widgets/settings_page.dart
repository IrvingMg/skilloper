import 'package:material_ui/material_ui.dart';

import '../theme/app_colors.dart';
import 'state_views.dart';

/// The page every settings screen shares: app bar, loading and error states with retry,
/// and a centred column up to 720px wide. An editable page passes [onSave]: it gets a Save
/// button, enabled only while [changed], and leaving with unsaved changes asks first.
class SettingsPage extends StatelessWidget {
  final String title;
  final List<Widget> children;
  final bool isLoading;
  final String? error;
  final String errorTitle;
  final VoidCallback? onRetry;
  final Future<void> Function()? onRefresh;
  final bool changed;
  final Future<void> Function()? onSave;

  /// Keeps Save disabled while saving or while a field is invalid.
  final bool canSave;

  const SettingsPage({
    required this.title,
    required this.children,
    super.key,
    this.isLoading = false,
    this.error,
    this.errorTitle = 'Could not load',
    this.onRetry,
    this.onRefresh,
    this.changed = false,
    this.onSave,
    this.canSave = true,
  });

  bool get _guardLeaving => onSave != null && changed;

  Future<void> _confirmLeave(BuildContext context) async {
    final discard = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Discard changes?'),
        content: const Text("Your changes haven't been saved."),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Keep editing'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            style: TextButton.styleFrom(foregroundColor: AppColors.error),
            child: const Text('Discard'),
          ),
        ],
      ),
    );
    if ((discard ?? false) && context.mounted) Navigator.pop(context);
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: !_guardLeaving,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) _confirmLeave(context);
      },
      child: Scaffold(
        backgroundColor: AppColors.surfaceWhite,
        appBar: AppBar(title: Text(title)),
        body: _buildBody(),
      ),
    );
  }

  Widget _buildBody() {
    if (isLoading) return const LoadingView();
    if (error != null) {
      return ErrorStateView(
        title: errorTitle,
        subtitle: error,
        onRetry: onRetry,
      );
    }
    final list = ListView(
      padding: const EdgeInsets.all(AppSpacing.pageSpacing),
      children: [
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 720),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < children.length; i++) ...[
                  if (i > 0) const SizedBox(height: AppSpacing.pageSpacing),
                  children[i],
                ],
                if (onSave != null) ...[
                  const SizedBox(height: AppSpacing.pageSpacing),
                  Align(
                    alignment: Alignment.centerRight,
                    child: FilledButton(
                      onPressed: changed && canSave ? onSave : null,
                      child: const Text('Save'),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ],
    );
    return onRefresh == null
        ? list
        : RefreshIndicator(onRefresh: onRefresh!, child: list);
  }
}
