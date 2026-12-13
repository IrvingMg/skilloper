import 'package:material_ui/material_ui.dart';

import '../theme/app_colors.dart';

/// A labelled group of settings: an optional title and action above a bordered card,
/// with dividers between its children.
class SettingsSection extends StatelessWidget {
  final String? title;
  final Widget? action;
  final List<Widget> children;

  const SettingsSection({
    required this.children,
    super.key,
    this.title,
    this.action,
  });

  @override
  Widget build(BuildContext context) {
    final divider = Divider(
      height: 1,
      color: AppColors.outline.withValues(alpha: 0.2),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (title != null || action != null)
          Padding(
            padding: const EdgeInsets.only(
              left: AppSpacing.xs,
              bottom: AppSpacing.sm,
            ),
            child: SizedBox(
              height: 40,
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      title ?? '',
                      style: Theme.of(context).textTheme.titleSmall?.copyWith(
                        color: AppColors.textSecondary,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  ?action,
                ],
              ),
            ),
          ),
        Material(
          color: AppColors.surface,
          clipBehavior: Clip.antiAlias,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
            side: BorderSide(color: AppColors.outline.withValues(alpha: 0.2)),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (var i = 0; i < children.length; i++) ...[
                if (i > 0) divider,
                children[i],
              ],
            ],
          ),
        ),
      ],
    );
  }
}
