import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'community.pb.dart';
import 'api.dart' as api;

class CommunityDetail extends StatelessWidget {
  final Community community;

  const CommunityDetail({super.key, required this.community});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return Column(
      spacing: defaults.spacing,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          mainAxisSize: MainAxisSize.max,
          children: [
            Flexible(
              child: Text.rich(
                TextSpan(
                  children: [
                    TextSpan(text: api.communities.domain(community.url), style: theme.textTheme.titleLarge),
                    if (community.description.isNotEmpty)
                      TextSpan(text: '  ${community.description}', style: theme.textTheme.bodyMedium),
                  ],
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
            Spacer(),
            Visibility(
              visible: community.hidden,
              child: Icon(Icons.lock, size: 16, color: theme.colorScheme.outline),
            ),
          ],
        ),
        ds.Timestamp.iso8601(
          community.createdAt,
          leading: Text('Created: ', style: theme.textTheme.bodySmall),
        ),
      ],
    );
  }
}
