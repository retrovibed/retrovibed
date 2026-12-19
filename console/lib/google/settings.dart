import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/google/api.dart' as api;
import 'package:retrovibed/community/api.scope.dart';
import 'package:url_launcher/url_launcher.dart';

class Settings extends StatefulWidget {
  const Settings({super.key});

  @override
  State<Settings> createState() => _SettingsState();
}

class _SettingsState extends State<Settings> with ds.Stateful, ds.LoadingState {
  Timer? _poll;
  api.YouTubeStatus _youtube = api.YouTubeStatus();

  @override
  void initState() {
    super.initState();
    ds.postframe(() => _fetch());
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  void _fetch() {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    final auth = [context.authz.meta.request];
    httpx
        .withRetry(() => context.apicommunity.youtube.status(options: auth))
        .then((v) {
          if (v.linked) _poll?.cancel();
          setState(() {
            loading = false;
            _youtube = v;
          });
        })
        .catchError((e) {
          setState(() {
            loading = false;
            cause = ds.errors.cause.unknown(e, onTap: _fetch);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    final auth = [context.authz.meta.request];
    return ds.loading.Guard(
      loading: loading,
      cause: cause,
      Padding(
        padding: defaults.padding,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: defaults.spacing,
          children: [
            Text("YouTube", style: theme.textTheme.titleMedium),
            Text(
              _youtube.linked ? "Connected" : "Not connected",
              style: theme.textTheme.bodySmall,
            ),
            SizedBox(
              width: double.infinity,
              child: _youtube.linked
                  ? ds.LoadingButton(
                      Text("Unlink"),
                      onPressed: () {
                        return httpx
                            .withRetry(
                              () => context.apicommunity.youtube.unlink(options: auth),
                            )
                            .then((_) => _fetch())
                            .catchError((e) {
                              setState(() {
                                cause = ds.errors.cause.unknown(e, onTap: _fetch);
                              });
                            });
                      },
                    )
                  : OutlinedButton(
                      onPressed: () {
                        authn.otp(options: [context.authz.cloud.request]).then((session) {
                          launchUrl(
                            api.YouTube.authUri(token: session.token),
                          );
                          _poll?.cancel();
                          _poll = Timer.periodic(
                            const Duration(seconds: 3),
                            (_) => _fetch(),
                          );
                        });
                      },
                      child: Text("Link YouTube"),
                    ),
            ),
          ],
        ),
      ),
    );
  }
}
