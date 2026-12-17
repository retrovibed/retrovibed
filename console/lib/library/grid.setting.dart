import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/storage.dart' as libstorage;
import 'package:retrovibed/storage/api.scope.dart';
import 'package:retrovibed/discovery.dart' as discovery;
import 'package:retrovibed/library/network.settings.dart';

class _GridItem extends StatelessWidget {
  final Widget child;
  const _GridItem(this.child);

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.Card(
      alignment: Alignment.topLeft,
      ClipRRect(borderRadius: defaults.borderRadius, child: child),
    );
  }
}

class GridSettings extends StatelessWidget {
  GridSettings({super.key});

  @override
  Widget build(BuildContext context) {
    final items = [
      _GridItem(discovery.Settings()),
      _GridItem(NetworkSettings()),
      _GridItem(
        libstorage.MinimalSettings.future(
          httpx.withRetry(
            () => context.apisettings.storage.get(
              options: [context.authz.meta.request],
            ),
          ),
          onChange: (v) {
            return context.apisettings.storage.create(
              v,
              options: [context.authz.meta.request],
            );
          },
        ),
      ),
    ];

    return LayoutBuilder(
      builder: (context, constraints) {
        const minheight = 750.0;
        const minCrossAxisExtent = 400.0;
        const maxCrossAxisExtent = 508.0;

        // returns (width, height) for a grid item at the given max extent,
        // where height is always minheight.
        final calc = (double extent) {
          final columns = (constraints.maxWidth / extent).ceil();
          final w = constraints.maxWidth / columns;
          return (w, minheight);
        };

        final (minW, minH) = calc(minCrossAxisExtent);
        final (maxW, maxH) = calc(maxCrossAxisExtent);
        final maxRatio = maxW / maxH;
        final compact = (minW > minH) && (maxW > maxH);

        if (compact) {
          return Column(mainAxisSize: MainAxisSize.min, children: items);
        }

        return ds.Grid(
          (context, i) => i,
          padding: EdgeInsets.zero,
          maxCrossAxisExtent: maxCrossAxisExtent,
          aspectRatio: maxRatio,
          children: items,
        );
      },
    );
  }
}
