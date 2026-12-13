import 'package:material_ui/material_ui.dart';

import '../models/collection.dart';
import 'collection_sheet.dart';

/// Shows the collection chosen for a new quiz and picks one with
/// [CollectionSheet] when tapped.
class CollectionField extends StatelessWidget {
  final FlatCollectionItem? selected;
  final ValueChanged<FlatCollectionItem?> onChanged;

  const CollectionField({
    super.key,
    required this.selected,
    required this.onChanged,
  });

  Future<void> _pick(BuildContext context) async {
    final choice = await showModalBottomSheet<CollectionChoice>(
      context: context,
      isScrollControlled: true,
      builder: (context) => CollectionSheet(
        title: 'Choose Collection',
        currentCollectionId: selected?.id,
        clearLabel: 'No collection',
      ),
    );
    if (choice != null) onChanged(choice.collection);
  }

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: () => _pick(context),
      borderRadius: BorderRadius.circular(4),
      child: InputDecorator(
        decoration: const InputDecoration(
          labelText: 'Collection (optional)',
          helperText:
              'Groups related quizzes, like a folder. You can change it later from Home.',
          border: OutlineInputBorder(),
          suffixIcon: Icon(Icons.folder_open_outlined),
        ),
        child: Text(
          selected?.fullPath ?? 'No collection',
          overflow: TextOverflow.ellipsis,
        ),
      ),
    );
  }
}
