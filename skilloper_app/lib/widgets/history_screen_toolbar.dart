import 'package:material_ui/material_ui.dart';

import '../theme/app_colors.dart';
import 'page_header.dart';
import 'search_filter_bar.dart';

class HistoryScreenToolbar extends StatelessWidget {
  final TextEditingController searchController;
  final ValueChanged<String> onSearchChanged;
  final List<FilterSection> filterSections;
  final List<SortOption> sortOptions;
  final String selectedSort;
  final ValueChanged<String> onSortChanged;
  final String? quizFilterTitle;
  final VoidCallback? onClearQuizFilter;

  const HistoryScreenToolbar({
    required this.searchController,
    required this.onSearchChanged,
    required this.filterSections,
    required this.sortOptions,
    required this.selectedSort,
    required this.onSortChanged,
    super.key,
    this.quizFilterTitle,
    this.onClearQuizFilter,
  });

  static const double _quizChipHeight = 40;
  static const double quizFilterRowHeight = AppSpacing.sm + _quizChipHeight;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          const PageHeader(
            title: 'Quiz History',
            subtitle: 'Review your past quiz attempts',
            icon: Icons.history,
          ),
          const SizedBox(height: AppSpacing.lg),
          SearchFilterBar(
            searchHint: 'Search history...',
            searchController: searchController,
            onSearchChanged: onSearchChanged,
            filterSections: filterSections,
            sortOptions: sortOptions,
            selectedSort: selectedSort,
            onSortChanged: onSortChanged,
          ),
          if (quizFilterTitle != null) ...[
            const SizedBox(height: AppSpacing.sm),
            SizedBox(
              height: _quizChipHeight,
              child: Align(
                alignment: Alignment.centerLeft,
                child: InputChip(
                  avatar: const Icon(Icons.quiz_outlined, size: 18),
                  label: Text(
                    quizFilterTitle!,
                    overflow: TextOverflow.ellipsis,
                  ),
                  onDeleted: onClearQuizFilter,
                  deleteButtonTooltipMessage: 'Clear quiz filter',
                  visualDensity: VisualDensity.compact,
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class HistoryScreenToolbarDelegate extends SliverPersistentHeaderDelegate {
  final HistoryScreenToolbar toolbar;

  HistoryScreenToolbarDelegate({required this.toolbar});

  double _calculateHeight() {
    const topPadding = AppSpacing.lg;
    final pageHeaderHeight = calculatePageHeaderHeight(hasSubtitle: true);
    const spacingAfterHeader = AppSpacing.lg;
    const searchBarHeight = 52.0;
    final quizFilterHeight = toolbar.quizFilterTitle != null
        ? HistoryScreenToolbar.quizFilterRowHeight
        : 0.0;
    return topPadding +
        pageHeaderHeight +
        spacingAfterHeader +
        searchBarHeight +
        quizFilterHeight;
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
    return ColoredBox(
      color: Theme.of(context).scaffoldBackgroundColor,
      child: Column(
        children: [
          const SizedBox(height: AppSpacing.lg),
          Expanded(child: toolbar),
        ],
      ),
    );
  }

  @override
  bool shouldRebuild(HistoryScreenToolbarDelegate oldDelegate) {
    // Toolbar is recreated on each build with new closures, so always rebuild
    return true;
  }
}
