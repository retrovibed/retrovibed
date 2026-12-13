import 'dart:io';

import 'package:flutter/foundation.dart' as foundation;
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
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/deeplink.dart';
import 'package:retrovibed/design.kit/theme.defaults.dart' as theming;
import 'package:retrovibed/ftux.dart' as ftux;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/routes.dart' as routes;

TextScaler autoscaling(BuildContext context) {
  // final width = MediaQuery.of(context).size.width;
  // print("autoscaling width ${width} - ${MediaQuery.of(context).size.height}");
  // if (width > 1920) {
  //   return TextScaler.linear(
  //     2.0,
  //   ).clamp(minScaleFactor: 0.8, maxScaleFactor: 4.0);
  // } else {
  //   return TextScaler.linear(1.0);
  // }

  return TextScaler.linear(1.0);
}

void main(List<String> args) async {
  // --smoke: initialize exactly as a normal launch would (proving things like
  // media_kit/libmpv wiring loaded successfully), then exit gracefully
  // instead of presenting the UI. Used by the AppImage smoke test to verify
  // the shipped artifact starts cleanly.
  final smoke = args.contains('--smoke');

  final rawDebugPrint = foundation.debugPrint;
  foundation.debugPrint = (String? message, {int? wrapWidth}) {
    rawDebugPrint('${DateTime.now()} $message', wrapWidth: wrapWidth);
  };

  await retro.run(() {
    if (smoke) {
      exit(0);
    }

    FlutterError.onError = FlutterError.dumpErrorToConsole;
    ErrorWidget.builder = (FlutterErrorDetails details) {
      FlutterError.dumpErrorToConsole(details);
      return Material(
        child: InkWell(
          onTap: () => ds.postframe(() => runApp(meta.UploadScope(Retrovibed()))),
          child: const Center(child: Text('Something went wrong. Tap to restart.')),
        ),
      );
    };

    runApp(meta.UploadScope(Retrovibed()));
  });
}

final ds.AsyncVoidCallback _startdaemon = () {
  retro.daemon();
  return meta.booting();
};

class Retrovibed extends StatelessWidget {
  Retrovibed({super.key});

  @override
  Widget build(BuildContext context) {
    final defaults = theming.Defaults.defaults;
    final btnstyle = ButtonStyle(
      mouseCursor: WidgetStateProperty.all(SystemMouseCursors.click),
    );
    return authn.DevelopmentScope(
      MaterialApp(
        debugShowCheckedModeBanner: false,
        darkTheme: ThemeData(
          brightness: Brightness.dark,
          hoverColor: ds.Defaults.defaults.highlight,
          iconButtonTheme: IconButtonThemeData(
            style: btnstyle,
          ),
          textButtonTheme: TextButtonThemeData(
            style: btnstyle,
          ),
          outlinedButtonTheme: OutlinedButtonThemeData(
            style: btnstyle,
          ),
          elevatedButtonTheme: ElevatedButtonThemeData(
            style: btnstyle,
          ),
          filledButtonTheme: FilledButtonThemeData(
            style: btnstyle,
          ),
          segmentedButtonTheme: SegmentedButtonThemeData(
            style: btnstyle,
          ),
          cardTheme: CardThemeData(margin: EdgeInsets.all(10.0)),
          inputDecorationTheme: InputDecorationTheme(
            focusColor: Colors.transparent,
          ),
          popupMenuTheme: PopupMenuThemeData(
            mouseCursor: WidgetStateProperty.all(SystemMouseCursors.click),
          ),
          listTileTheme: ListTileThemeData(
            mouseCursor: WidgetStateProperty.all(SystemMouseCursors.click),
          ),
          sliderTheme: SliderThemeData(
            overlayShape: SliderComponentShape.noOverlay,
          ),
        ),
        themeMode: ThemeMode.dark,
        builder: (context, child) {
          final isCompact =
              MediaQuery.of(context).size.width < theming.Defaults.defaults.compact || theming.Defaults.defaults.mobile;
          return MediaQuery(
            data: MediaQuery.of(context).copyWith(textScaler: autoscaling(context)),
            child: Theme(
              data: Theme.of(context).copyWith(extensions: [defaults.copyWith(isCompact: isCompact)]),
              child: ds.MaterialLegacy(child ?? ds.Empty),
            ),
          );
        },
        home: Material(
          child: SafeArea(
            child: ds.Full(
              ds.LoadingGuard(
                ds.ErrorBoundary(
                  ds.HelpScope(
                    authn.Login(
                      authenticated: _startdaemon,
                      meta.EndpointAuto(
                        authn.AuthzCache<authn.AuthzMeta>(
                          current: authn.AuthzCache.retrying((context, {host}) => meta.authz.current(host: host)),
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
            ),
          ),
        ),
      ),
    );
  }
}
