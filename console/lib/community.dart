import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/community/list.display.dart';

export 'package:retrovibed/community/api.dart';
export 'package:retrovibed/community/api.scope.dart';

class AutoHelp extends StatelessWidget {
  final Widget child;
  const AutoHelp(this.child, {super.key});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return ds.HelpAuto(
      child,
      cacheid: 'community',
      title: Text("Community", style: theme.textTheme.titleMedium),
      content: const Text(
        "Connect and share with other users. Browse community-curated "
        "collections, join groups, and discover new content shared by "
        "people with similar tastes.",
      ),
    );
  }
}

class Management extends StatelessWidget {
  final EdgeInsets margin;
  final EdgeInsets padding;
  const Management({
    super.key,
    this.margin = EdgeInsets.zero,
    this.padding = EdgeInsets.zero,
  });

  @override
  Widget build(BuildContext context) {
    return ListDisplay(margin: margin, padding: padding);
  }
}
