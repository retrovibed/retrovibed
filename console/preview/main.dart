import 'package:material_ui/material_ui.dart';

import 'package:retrovibed/billing.dart' as billing;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/remote.dart' as remote;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/community/api.dev.dart' as communityfake;
import 'package:retrovibed/meta/api.dev.dart' as apifake;
import 'package:retrovibed/deeplink.dart';
import 'package:retrovibed/ftux.dart' as ftux;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/routes.dart' as routes;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/themed.dart';

import 'preview.registry.gen.dart';
import 'scopes.dart';

// the daemon every preview widget targets, context.endpoint reads it.
final _endpoint = ValueNotifier(meta.Daemon(hostname: "preview.local"));

void main() {
  // previews never reach the network, and must not depend on the native library's build flavour.
  httpx.defaultmetaendpoint = () => "preview.local";
  print("previews discovered: ${discovered.length}");
  runApp(const PreviewNativeApp());
}

class PreviewNativeApp extends StatelessWidget {
  const PreviewNativeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return Themed(
      // the preview app never sets the cache root, so a filesystem storage would write into the working directory.
      gated: ds.Storage.memory,
      authn.SessionAPI(
        login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
        signup: () async => authn.Session(),
        current: (token) async => authn.Session(
          token: 'session-token',
          account: authn.Account(id: communityfake.data.account),
          profile: meta.Profile(id: 'profile-1'),
          expires: ds.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
        ),
        child: authn.Endpoint(
          endpoint: _endpoint,
          PreviewScopes(
            ds.Full(
              ds.Overlay.keypress(
                authn.Startup(
                  checkkey: () => Future.value(true),
                  guest: () async {},
                  publicKey: () => "hello world",
                  daemon: () => retro.run(ds.fnAsyncNoop, checkpointdb: ds.fnAsyncNoop),
                  meta.EndpointAuto(
                    authn.AuthzCache<authn.AuthzMeta>(
                      current: authn.AuthzCache.retrying((context, {host}) => meta.authz.fake(host: host)),
                      authn.Authenticated(
                        authn.AuthzCache<authn.AuthzCloud>.lazy(
                          current: (context, {host}) => apifake.authz.current(host: host),
                          authn.LocalOnlyGuard(
                            downloads.DownloadingScope(
                              // no autopeering, the preview must not reach the network.
                              autopeer: (id, {options = const []}) async {},
                              DeepLink(
                                media.Playlist(
                                  tracing: media.Playlist.tracer,
                                  remote.RemoteControlListener(
                                    ftux.AutoHelp(const routes.Routes()),
                                  ),
                                ),
                              ),
                            ),
                            (child) => authn.AttributionCache(billing.Registered(child)),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
                ds.build((context) {
                  final theme = Theme.of(context);
                  return ds.Container(
                    decoration: BoxDecoration(color: theme.colorScheme.surfaceContainerLowest),
                    SingleChildScrollView(
                      child: Column(children: discovered.map((v) => v()).toList()),
                    ),
                  );
                }),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
