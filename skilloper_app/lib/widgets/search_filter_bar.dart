import 'package:material_ui/material_ui.dart';
import '../theme/app_colors.dart';
import '../theme/app_icons.dart';
import '../utils/score_band.dart';

class FilterOption {
  final String value;
  final String label;
  final String? detail;

  const FilterOption({required this.value, required this.label, this.detail});
}

/// One group of choices in a [FilterMenuButton]; an empty [selected] value means All.
class FilterSection {
  final String? title;
  final List<FilterOption> options;
  final String selected;
  final ValueChanged<String> onChanged;

  const FilterSection({
    required this.options,
    required this.selected,
    required this.onChanged,
    this.title,
  });
}

class SortOption {
  final String value;
  final String label;

  const SortOption({required this.value, required this.label});
}

/// Common filter options for quiz type (practice/exam)
const kQuizTypeFilterOptions = [
  FilterOption(value: 'practice', label: 'Practice'),
  FilterOption(value: 'exam', label: 'Exam'),
];

/// Last score filter options (home screen)
const kLastScoreFilterOptions = [
  FilterOption(value: 'not_tried', label: 'Not tried'),
  FilterOption(
    value: 'low',
    label: 'Low',
    detail: 'under ${ScoreBand.lowBelow}%',
  ),
  FilterOption(
    value: 'medium',
    label: 'Medium',
    detail: '${ScoreBand.lowBelow}–${ScoreBand.highFrom - 1}%',
  ),
  FilterOption(
    value: 'high',
    label: 'High',
    detail: '${ScoreBand.highFrom}% and up',
  ),
];

/// Sort options for quizzes (home screen)
const kQuizSortOptions = [
  SortOption(value: 'date_desc', label: 'Newest first'),
  SortOption(value: 'date_asc', label: 'Oldest first'),
  SortOption(value: 'title_asc', label: 'Title A-Z'),
  SortOption(value: 'title_desc', label: 'Title Z-A'),
  SortOption(value: 'played_desc', label: 'Recently played'),
  SortOption(value: 'score_asc', label: 'Lowest score first'),
];

/// Sort options for attempts (history screen)
const kAttemptSortOptions = [
  SortOption(value: 'date_desc', label: 'Newest first'),
  SortOption(value: 'date_asc', label: 'Oldest first'),
  SortOption(value: 'score_desc', label: 'Highest score'),
  SortOption(value: 'score_asc', label: 'Lowest score'),
  SortOption(value: 'title_asc', label: 'Title A-Z'),
  SortOption(value: 'title_desc', label: 'Title Z-A'),
];

class SearchFilterBar extends StatefulWidget {
  final String searchHint;
  final TextEditingController searchController;
  final ValueChanged<String> onSearchChanged;
  final List<FilterSection> filterSections;
  final List<SortOption>? sortOptions;
  final String? selectedSort;
  final ValueChanged<String>? onSortChanged;

  const SearchFilterBar({
    required this.searchHint,
    required this.searchController,
    required this.onSearchChanged,
    super.key,
    this.filterSections = const [],
    this.sortOptions,
    this.selectedSort,
    this.onSortChanged,
  });

  @override
  State<SearchFilterBar> createState() => _SearchFilterBarState();
}

class _SearchFilterBarState extends State<SearchFilterBar> {
  @override
  void initState() {
    super.initState();
    widget.searchController.addListener(_onControllerChanged);
  }

  @override
  void didUpdateWidget(SearchFilterBar oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.searchController != widget.searchController) {
      oldWidget.searchController.removeListener(_onControllerChanged);
      widget.searchController.addListener(_onControllerChanged);
    }
  }

  @override
  void dispose() {
    widget.searchController.removeListener(_onControllerChanged);
    super.dispose();
  }

  void _onControllerChanged() {
    setState(() {});
  }

  String _getSelectedSortLabel() {
    final sortOptions = widget.sortOptions;
    final selectedSort = widget.selectedSort;
    if (sortOptions == null || sortOptions.isEmpty) return '';
    if (selectedSort == null || selectedSort.isEmpty) {
      return sortOptions.first.label;
    }
    return sortOptions
        .firstWhere(
          (o) => o.value == selectedSort,
          orElse: () => sortOptions.first,
        )
        .label;
  }

  @override
  Widget build(BuildContext context) {
    final hasText = widget.searchController.text.isNotEmpty;

    return LayoutBuilder(
      builder: (context, constraints) {
        // On narrow screens, hide labels in filter/sort buttons
        final isNarrow = constraints.maxWidth < 480;

        return Row(
          children: [
            Expanded(
              child: TextField(
                controller: widget.searchController,
                onChanged: widget.onSearchChanged,
                decoration: InputDecoration(
                  hintText: widget.searchHint,
                  hintStyle: const TextStyle(
                    color: AppColors.textDisabled,
                    fontSize: 14,
                  ),
                  prefixIcon: const Icon(
                    Icons.search,
                    color: AppColors.textDisabled,
                    size: AppIconSizes.lg,
                  ),
                  suffixIcon: hasText
                      ? IconButton(
                          icon: const Icon(
                            Icons.clear,
                            color: AppColors.textDisabled,
                            size: AppIconSizes.md,
                          ),
                          onPressed: () {
                            widget.searchController.clear();
                            widget.onSearchChanged('');
                          },
                        )
                      : null,
                  filled: true,
                  fillColor: AppColors.surfaceVariant,
                  contentPadding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 12,
                  ),
                  border: const OutlineInputBorder(
                    borderRadius: AppRadius.smAll,
                    borderSide: BorderSide.none,
                  ),
                  enabledBorder: const OutlineInputBorder(
                    borderRadius: AppRadius.smAll,
                    borderSide: BorderSide.none,
                  ),
                  focusedBorder: const OutlineInputBorder(
                    borderRadius: AppRadius.smAll,
                    borderSide: BorderSide(
                      color: AppColors.primary,
                      width: 1.5,
                    ),
                  ),
                ),
              ),
            ),

            if (widget.filterSections.isNotEmpty) ...[
              const SizedBox(width: AppSpacing.md),

              FilterMenuButton(
                sections: widget.filterSections,
                showLabel: !isNarrow,
              ),
            ],

            if (widget.sortOptions != null &&
                widget.sortOptions!.isNotEmpty &&
                widget.onSortChanged != null) ...[
              const SizedBox(width: AppSpacing.sm),
              PopupMenuButton<String>(
                onSelected: widget.onSortChanged,
                offset: const Offset(0, 45),
                shape: const RoundedRectangleBorder(
                  borderRadius: AppRadius.smAll,
                ),
                child: Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 12,
                  ),
                  decoration: const BoxDecoration(
                    color: AppColors.surfaceVariant,
                    borderRadius: AppRadius.smAll,
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      const Icon(
                        Icons.swap_vert,
                        size: AppIconSizes.lg,
                        color: AppColors.textTertiary,
                      ),
                      if (!isNarrow) ...[
                        const SizedBox(width: AppSpacing.xs + 2),
                        Text(
                          _getSelectedSortLabel(),
                          style: const TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w500,
                            color: AppColors.textTertiary,
                          ),
                        ),
                      ],
                      const SizedBox(width: AppSpacing.xs),
                      const Icon(
                        Icons.arrow_drop_down,
                        size: AppIconSizes.lg,
                        color: AppColors.textTertiary,
                      ),
                    ],
                  ),
                ),
                itemBuilder: (context) => widget.sortOptions!
                    .map(
                      (option) => PopupMenuItem<String>(
                        value: option.value,
                        child: Row(
                          children: [
                            _CheckIcon(
                              isSelected:
                                  widget.selectedSort == option.value ||
                                  (widget.selectedSort?.isEmpty ?? true) &&
                                      option == widget.sortOptions!.first,
                            ),
                            const SizedBox(width: AppSpacing.sm),
                            Text(option.label),
                          ],
                        ),
                      ),
                    )
                    .toList(),
              ),
            ],
          ],
        );
      },
    );
  }
}

class _CheckIcon extends StatelessWidget {
  final bool isSelected;

  const _CheckIcon({required this.isSelected});

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 18,
      child: isSelected
          ? const Icon(
              Icons.check,
              size: AppIconSizes.md,
              color: AppColors.primary,
            )
          : null,
    );
  }
}

/// Dropdown filter button with one or more [FilterSection]s.
class FilterMenuButton extends StatelessWidget {
  final List<FilterSection> sections;
  final String allLabel;
  final bool showLabel;

  const FilterMenuButton({
    required this.sections,
    super.key,
    this.allLabel = 'All',
    this.showLabel = true,
  });

  @override
  Widget build(BuildContext context) {
    final activeLabels = [
      for (final section in sections)
        for (final option in section.options)
          if (option.value == section.selected) option.label,
    ];
    final hasFilter = activeLabels.isNotEmpty;
    final color = hasFilter ? AppColors.primary : AppColors.textTertiary;

    return PopupMenuButton<(int, String)>(
      onSelected: (choice) => sections[choice.$1].onChanged(choice.$2),
      offset: const Offset(0, 45),
      shape: const RoundedRectangleBorder(borderRadius: AppRadius.smAll),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
        decoration: BoxDecoration(
          color: hasFilter
              ? AppColors.primary.withValues(alpha: 0.1)
              : AppColors.surfaceVariant,
          borderRadius: AppRadius.smAll,
          border: hasFilter
              ? Border.all(color: AppColors.primary, width: 1.5)
              : null,
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.filter_list, size: AppIconSizes.lg, color: color),
            if (showLabel) ...[
              const SizedBox(width: AppSpacing.xs + 2),
              Text(
                hasFilter ? activeLabels.join(', ') : allLabel,
                style: TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w500,
                  color: color,
                ),
              ),
            ],
            const SizedBox(width: AppSpacing.xs),
            Icon(Icons.arrow_drop_down, size: AppIconSizes.lg, color: color),
          ],
        ),
      ),
      itemBuilder: (context) => [
        for (final (index, section) in sections.indexed) ...[
          if (index > 0) const PopupMenuDivider(),
          if (section.title != null)
            PopupMenuItem<(int, String)>(
              enabled: false,
              height: 32,
              child: Text(
                section.title!,
                style: const TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: AppColors.textTertiary,
                ),
              ),
            ),
          for (final option in [
            FilterOption(value: '', label: allLabel),
            ...section.options,
          ])
            PopupMenuItem<(int, String)>(
              value: (index, option.value),
              child: Row(
                children: [
                  _CheckIcon(isSelected: section.selected == option.value),
                  const SizedBox(width: AppSpacing.sm),
                  Text(option.label),
                  if (option.detail != null) ...[
                    const SizedBox(width: AppSpacing.sm),
                    Text(
                      option.detail!,
                      style: const TextStyle(
                        fontSize: 12,
                        color: AppColors.textTertiary,
                      ),
                    ),
                  ],
                ],
              ),
            ),
        ],
      ],
    );
  }
}
