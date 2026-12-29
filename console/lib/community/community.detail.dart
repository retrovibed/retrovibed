import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/lucene.dart' as lucene;
import 'community.pb.dart';
import 'api.dart' as api;

class CommunityDetail extends StatelessWidget {
  final Community community;

  const CommunityDetail({super.key, required this.community});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final domain = api.communities.domain(community.url);
    final genres = lucene.genreset.slugs(community.genres).expand((g) => g.split('.')).toSet();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          mainAxisSize: MainAxisSize.max,
          children: [
            Flexible(
              child: Text.rich(
                textAlign: TextAlign.start,
                TextSpan(
                  children: [
                    TextSpan(
                      text: community.description.isEmpty ? domain : community.description,
                      style: theme.textTheme.titleLarge,
                    ),
                    if (community.description.isNotEmpty && domain.isNotEmpty)
                      TextSpan(
                        text: '  $domain',
                        style: theme.textTheme.bodySmall?.copyWith(color: theme.disabledColor),
                      ),
                  ],
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
        ),
        Row(
          spacing: ds.Defaults.kSpacing / 2,
          children: [
            if (community.hidden) Icon(Icons.lock, size: 12, color: theme.colorScheme.outline),
            // the timestamp text has no style of its own, it takes the ambient one.
            DefaultTextStyle.merge(
              style: theme.textTheme.bodySmall,
              child: ds.Timestamp.iso8601(
                community.createdAt,
                leading: Text('Created: ', style: theme.textTheme.bodySmall),
              ),
            ),
          ],
        ),
        if (genres.isNotEmpty)
          Wrap(
            spacing: ds.Defaults.kSpacing / 2,
            children: genres
                .map(
                  (g) => Chip(
                    label: Text(g, style: theme.textTheme.bodySmall),
                    padding: EdgeInsets.zero,
                    visualDensity: VisualDensity.compact,
                    materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  ),
                )
                .toList(),
          ),
      ],
    );
  }
}
