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
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/routes.dart' as routes;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/themed.dart';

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
                            tracing: (ctx, q, hid, m, watched, pos, dur) {
                              if (m.traced) return; // dont double count traced media.
                              medialib.recent
                                  .record(
                                    medialib.RecentRecordRequest(
                                      media: medialib.Media(id: m.current.id),
                                      position: ds.Int64(pos.inMilliseconds),
                                      duration: ds.Int64(dur.inMilliseconds),
                                      query: q,
                                      mimetype: mimex.category([m.current.mimetype]),
                                    ),
                                    options: [ctx.authz.meta.request],
                                  )
                                  .then((v) {})
                                  .catchError((cause) {
                                    print(
                                      "failed to record watch event ${pos}/${dur} - ${q} - ${cause}",
                                    );
                                  })
                                  .ignore();

                              medialib.recent
                                  .history(
                                    medialib.WatchHistoryRecordRequest(
                                      record: medialib.WatchHistoryRecord(
                                        id: hid,
                                        mediaId: m.current.id,
                                        duration: ds.Int64(watched.inMilliseconds),
                                      ),
                                    ),
                                    options: [ctx.authz.meta.request],
                                  )
                                  .then((v) {
                                    print(
                                      "recorded watch history ${hid}/${m.current.id}/${watched}",
                                    );
                                  })
                                  .catchError((cause) {
                                    print(
                                      "failed to record watch history ${hid}/${m}/${watched} - ${cause}",
                                    );
                                  })
                                  .ignore();
                            },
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
          ),
        ),
      ),
    );
  }
}
