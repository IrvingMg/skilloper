import 'package:material_ui/material_ui.dart';

import '../models/plan.dart';
import '../theme/app_colors.dart';

/// Free/Premium switch used wherever an Admin picks a Plan; disabled when [onChanged] is null.
class PlanSelector extends StatelessWidget {
  final Plan value;
  final ValueChanged<Plan>? onChanged;

  const PlanSelector({required this.value, this.onChanged, super.key});

  @override
  Widget build(BuildContext context) {
    return SegmentedButton<Plan>(
      segments: [
        for (final plan in Plan.values)
          ButtonSegment(
            value: plan,
            label: SizedBox(
              width: 64,
              child: Text(plan.label, textAlign: TextAlign.center),
            ),
          ),
      ],
      selected: {value},
      showSelectedIcon: false,
      onSelectionChanged: onChanged == null
          ? null
          : (selection) {
              if (selection.first != value) onChanged!(selection.first);
            },
      style: ButtonStyle(
        visualDensity: VisualDensity.compact,
        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
        textStyle: const WidgetStatePropertyAll(
          TextStyle(fontSize: 13, fontWeight: FontWeight.w600),
        ),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          if (!states.contains(WidgetState.selected)) return null;
          return states.contains(WidgetState.disabled)
              ? AppColors.surfaceContainerHigh
              : AppColors.primary;
        }),
        foregroundColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.selected)) {
            return states.contains(WidgetState.disabled)
                ? AppColors.onPrimaryContainer
                : AppColors.textOnPrimary;
          }
          return states.contains(WidgetState.disabled)
              ? AppColors.textDisabled
              : AppColors.textSecondary;
        }),
        side: const WidgetStatePropertyAll(
          BorderSide(color: AppColors.outline),
        ),
      ),
    );
  }
}
