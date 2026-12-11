import 'package:material_ui/material_ui.dart';

import '../models/collection.dart';
import 'collection_dialog.dart';

/// Picks the collection for a new quiz, or creates one and selects it.
class CollectionPicker extends StatefulWidget {
  final List<FlatCollectionItem> collections;
  final int? selectedId;
  final ValueChanged<int?> onChanged;

  /// Creates a collection with this name; returns null if that failed.
  final Future<FlatCollectionItem?> Function(String name) onCreate;

  const CollectionPicker({
    super.key,
    required this.collections,
    required this.selectedId,
    required this.onChanged,
    required this.onCreate,
  });

  @override
  State<CollectionPicker> createState() => _CollectionPickerState();
}

class _CollectionPickerState extends State<CollectionPicker> {
  static const int _newCollection = -1;

  // Rebuilds the field after a cancelled "New collection…", which the
  // dropdown would otherwise keep showing as selected.
  int _resets = 0;

  Future<void> _create() async {
    final result = await showDialog<Map<String, String>>(
      context: context,
      builder: (context) => const CollectionDialog(),
    );
    final name = result?['name'];
    final created = name == null ? null : await widget.onCreate(name);
    if (!mounted) return;
    setState(() => _resets++);
    if (created != null) widget.onChanged(created.id);
  }

  @override
  Widget build(BuildContext context) {
    final selected = widget.collections.any((c) => c.id == widget.selectedId)
        ? widget.selectedId
        : null;
    return DropdownButtonFormField<int?>(
      key: ValueKey((selected, widget.collections.length, _resets)),
      initialValue: selected,
      isExpanded: true,
      decoration: const InputDecoration(
        labelText: 'Collection (optional)',
        helperText:
            'Groups related quizzes, like a folder. You can change it later from Home.',
        border: OutlineInputBorder(),
      ),
      items: [
        const DropdownMenuItem<int?>(child: Text('No collection')),
        ...widget.collections.map(
          (c) => DropdownMenuItem<int?>(
            value: c.id,
            child: Text(c.fullPath, overflow: TextOverflow.ellipsis),
          ),
        ),
        const DropdownMenuItem<int?>(
          value: _newCollection,
          child: Text('New collection…'),
        ),
      ],
      onChanged: (v) {
        if (v == _newCollection) {
          _create();
        } else {
          widget.onChanged(v);
        }
      },
    );
  }
}
