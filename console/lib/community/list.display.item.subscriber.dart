import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'api.dart';
import 'community.detail.dart';
import 'community.button.subscribe.dart';
import 'content.display.read.only.dart';

class SubscriberListDisplayItem extends StatelessWidget {
  final Community community;
  final void Function(Community)? onChanged;

  const SubscriberListDisplayItem({
    super.key,
    required this.community,
    this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.TableRow.single(
      padding: defaults.padding / 2,
      ds.CompactingMenu([
        ds.CompactingMenu.expanded(CommunityDetail(community: community)),
        ds.CompactingMenu.pinned(
          SubscribeButton(
            community: community,
            onChanged: onChanged,
          ),
        ),
      ]),
      expanded: Container(
        padding: defaults.padding / 2,
        decoration: BoxDecoration(
          color: theme.colorScheme.surfaceContainerHighest.withValues(
            alpha: 0.3,
          ),
          borderRadius: defaults.borderRadius,
        ),
        child: ContentDisplayReadOnly(community: community),
      ),
    );
  }
}
