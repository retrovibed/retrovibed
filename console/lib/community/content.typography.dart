import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/mimex.dart' as mimex;

// how a piece of community content is displayed in a row, published or about to be.
class ContentTypography extends StatelessWidget {
  final String title;
  final String mimetype;
  // displayed beneath the title.
  final List<Widget> subtitle;
  final List<Widget> leading;
  final List<Widget> trailing;

  const ContentTypography(
    this.title, {
    super.key,
    required this.mimetype,
    this.subtitle = const [],
    this.leading = const [],
    this.trailing = const [],
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return Row(
      spacing: defaults.spacing,
      children: [
        ...leading,
        Icon(mimex.icon(mimetype), color: theme.colorScheme.primary),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: theme.textTheme.bodyLarge,
                overflow: TextOverflow.ellipsis,
              ),
              if (subtitle.isNotEmpty) Wrap(children: subtitle),
            ],
          ),
        ),
        ...trailing,
      ],
    );
  }
}
