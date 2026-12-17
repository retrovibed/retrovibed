import 'dart:io';

import 'package:flutter/foundation.dart' as foundation;
import 'package:material_ui/material_ui.dart';

import 'package:retrovibed/billing.dart' as billing;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/remote.dart' as remote;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/meta/api.deeppool.dart' as deeppool;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/deeplink.dart';
import 'package:retrovibed/ftux.dart' as ftux;
import 'package:retrovibed/routes.dart' as routes;
import 'package:retrovibed/themed.dart';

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
      // opaque, otherwise whatever is stacked underneath (e.g. a carousel's empty text) bleeds through.
      return Builder(
        builder: (context) => Material(
          color: Theme.of(context).colorScheme.surface,
          child: InkWell(
            onTap: () => ds.postframe(() => runApp(meta.UploadScope(Retrovibed()))),
            child: const Center(child: Text('Something went wrong. Tap to restart.')),
          ),
        ),
      );
    };

    runApp(Retrovibed());
  });
}

class Retrovibed extends StatelessWidget {
  Retrovibed({super.key});

  @override
  Widget build(BuildContext context) {
    return Themed(
      ds.Full(
        authn.Startup(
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
                    downloads.DownloadingScope(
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
      ),
    );
  }
}
