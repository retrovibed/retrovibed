import 'package:material_ui/material_ui.dart';

import 'package:retrovibed/billing.dart' as billing;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/remote.dart' as remote;
import 'package:retrovibed/library.dart' as medialib;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/meta/api.deeppool.dart' as deeppool;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/deeplink.dart';
import 'package:retrovibed/ftux.dart' as ftux;
import 'package:retrovibed/routes.dart' as routes;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/themed.dart';

import 'preview.registry.gen.dart';

void main() {
  runApp(const PreviewNativeApp());
}

class PreviewNativeApp extends StatelessWidget {
  const PreviewNativeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return Themed(
      authn.SessionAPI(
        login: () async => authn.Authed(profiles: [authn.Authn(token: 'profile-token')]),
        signup: () async => authn.Session(),
        current: (token) async => authn.Session(
          token: 'session-token',
          profile: meta.Profile(id: 'profile-1'),
          expires: ds.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
        ),
        child: medialib.EndpointsScope.faked(
          child: ds.Full(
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
                        current: (context, {host}) => httpx.withRetry(
                          () => deeppool.authz(options: [context.session.request]),
                          checks: const [...httpx.RetryChecks.auto, httpx.RetryChecks.unauthorized],
                        ),
                        authn.LocalOnlyGuard(
                          DeepLink(
                            media.Playlist(
                              tracing: media.Playlist.tracer,
                              remote.RemoteControlListener(
                                ftux.AutoHelp(const routes.Routes()),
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
                  Column(children: discovered.map((v) => v()).toList()),
                );
              }),
            ),
          ),
        ),
      ),
    );
  }
}
