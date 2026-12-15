import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'recent.dart';
import 'releases.dart';
import 'recommendations.dart';

class Home extends StatelessWidget {
  const Home(
    this.mimetype, {
    super.key,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.decoration,
    this.constraints,
    this.alignment,
    this.clipBehavior = Clip.none,
  });

  final String mimetype;
  final EdgeInsets padding;
  final EdgeInsets margin;
  final BoxDecoration? decoration;
  final BoxConstraints? constraints;
  final Alignment? alignment;
  final Clip clipBehavior;

  @override
  Widget build(BuildContext context) {
    return ds.build((context) {
      final defaults = ds.Defaults.of(context);
      final compact = defaults.isCompact;
      return ds.Container(
        alignment: alignment ?? Alignment.topCenter,
        padding: padding,
        margin: margin,
        decoration: (decoration ?? const BoxDecoration()).copyWith(
          color: decoration?.color ?? Colors.transparent,
        ),
        constraints: constraints,
        clipBehavior: clipBehavior,
        Column(
          spacing: defaults.spacing,
          verticalDirection: compact ? VerticalDirection.up : VerticalDirection.down,
          children: [
            Recent(mimetype),
            Recommendations(mimetype),
            if (context.developer.releases) NewReleases(mimetype),
          ],
        ),
      );
    });
  }
}
