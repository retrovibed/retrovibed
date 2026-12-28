import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/mimex.dart' as mimex;
import 'content.typography.dart';
import 'publish.item.dart';

// selects the library content to publish, files uploaded here are reported so they can be selected.
class PublishContent extends StatelessWidget {
  // the selected content.
  final List<PublishItem> items;
  final void Function(media.Media) onToggle;
  final void Function(media.Media) onUploaded;
  final VoidCallback onContinue;

  const PublishContent({
    super.key,
    required this.items,
    required this.onToggle,
    required this.onUploaded,
    required this.onContinue,
  });

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final action = Padding(
      padding: defaults.padding / 2,
      child: ElevatedButton.icon(
        onPressed: items.isEmpty ? null : onContinue,
        icon: const Icon(Icons.check),
        label: Text(items.isEmpty ? 'Continue' : 'Continue (${items.length})'),
      ),
    );

    return lib.AvailableListDisplay(
      onUploaded: onUploaded,
      // compact layouts are flipped, the leading widgets are the ones at the bottom.
      leading: [if (defaults.isCompact) action],
      trailing: [if (!defaults.isCompact) action],
      // a directory has no content of its own to publish.
      row: (v) => v.mimetype == mimex.directory
          ? ds.Empty
          : ds.TableRow.single(
              key: ValueKey(v.id),
              onTap: () => onToggle(v),
              ContentTypography(
                v.description,
                mimetype: v.mimetype,
                leading: [
                  Checkbox(value: items.any((i) => i.media.id == v.id), onChanged: (_) => onToggle(v)),
                ],
              ),
            ),
    );
  }
}
