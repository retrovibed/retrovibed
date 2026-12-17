import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/torrents.dart' as torrents;
import 'package:retrovibed/dht.dart' as dht;
import 'package:retrovibed/storage/api.scope.dart';

class NetworkSettings extends StatelessWidget {
  const NetworkSettings({super.key});

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      spacing: defaults.spacing / 2.5,
      children: [
        ds.Heading(Text("sharing")),
        torrents.Settings.future(
          httpx.withRetry(() => context.apisettings.torrents.get(options: [context.authz.meta.request])),
          onChange: (v) => context.apisettings.torrents.create(v, options: [context.authz.meta.request]),
        ),
        ds.Heading(Text("dht")),
        dht.Settings.future(
          httpx.withRetry(() => context.apisettings.dht.get(options: [context.authz.meta.request])),
          onChange: (v) => context.apisettings.dht.create(v, options: [context.authz.meta.request]),
        ),
      ],
    );
  }
}
