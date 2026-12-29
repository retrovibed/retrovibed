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

    return Row(
      spacing: ds.Defaults.kSpacing,
      children: [
        ClipRRect(
          borderRadius: ds.Defaults.kBorderRadius,
          child: SizedBox.square(
            dimension: 48,
            child: ds.Image.precache(
              context,
              community.posterUrl,
              fit: BoxFit.cover,
              missing: ds.Empty,
            ),
          ),
        ),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(
                width: double.infinity,
                // the created date moves below the title when there isn't enough space for both.
                child: Wrap(
                  spacing: ds.Defaults.kSpacing / 2,
                  children: [
                    Text.rich(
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
                    Row(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.baseline,
                      textBaseline: TextBaseline.alphabetic,
                      spacing: ds.Defaults.kSpacing / 2,
                      children: [
                        // a wrap can't align baselines, the empty title gives both the same one.
                        Text('', style: theme.textTheme.titleLarge),
                        if (community.hidden) Icon(Icons.lock, size: 12, color: theme.colorScheme.outline),
                        // the timestamp text has no style of its own, it takes the ambient one.
                        DefaultTextStyle.merge(
                          style: theme.textTheme.labelSmall?.copyWith(color: theme.disabledColor),
                          child: ds.Timestamp.iso8601(community.createdAt),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
              if (genres.isNotEmpty)
                Wrap(
                  spacing: ds.Defaults.kSpacing / 2,
                  children: genres
                      .map(
                        (g) => Chip(
                          label: Text(g, style: theme.textTheme.bodySmall),
                          padding: EdgeInsets.zero,
                          shape: const RoundedRectangleBorder(borderRadius: ds.Defaults.kBorderRadius),
                          visualDensity: VisualDensity.compact,
                          materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                        ),
                      )
                      .toList(),
                ),
            ],
          ),
        ),
      ],
    );
  }
}
