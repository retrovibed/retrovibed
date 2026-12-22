import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta/api.dart' as meta;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:url_launcher/url_launcher.dart';
import './overview.dart';

class Card extends StatefulWidget {
  final EdgeInsets margin;
  final Function(Widget w)? onPressed;
  final Future<authn.Session> Function(BuildContext) session;
  final Future<meta.Authn> Function() current;
  const Card({
    super.key,
    this.margin = EdgeInsets.zero,
    this.onPressed,
    this.session = authn.sessions.auto,
    this.current = meta.current,
  });

  @override
  State<Card> createState() => _CardState();
}

class _CardState extends State<Card> with ds.Stateful, ds.LoadingState {
  String _fallbackUsername = retro.username();
  authn.Session _session = authn.sessions.zero();
  meta.Authn _authn = meta.Authn();

  @override
  void initState() {
    super.initState();
    _fetch();
  }

  void _fetch() {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    Future.wait([
          httpx.withRetry(() => widget.session(context)),
          httpx.withRetry(() => widget.current()),
        ])
        .then((results) {
          setState(() {
            loading = false;
            _session = results[0] as authn.Session;
            _authn = results[1] as meta.Authn;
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
    final _openWebConsole = () {
      httpx
          .withRetry(
            () => authn.otp(options: [context.authz.cloud.request]),
          )
          .then((r) {
            final Uri q = Uri.https(httpx.consoleendpoint(), "/", {
              "lt": r.token,
            });
            launchUrl(q);
          })
          .catchError((e) {
            setState(() {
              cause = ds.errors.cause.unknown(e, onTap: _fetch);
            });
          });
    };

    final tap = widget.onPressed == null ? null : () => widget.onPressed!(const Overview());
    return ds.Card(
      alignment: Alignment.center,
      margin: widget.margin,
      onTap: tap,
      help: ds.Hint(const Text("manage user profiles")),
      ds.loading.Guard(
        loading: loading,
        cause: cause,
        Column(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          spacing: defaults.spacing / 4,
          children: [
            Text("Profile", style: theme.textTheme.titleMedium),
            ds.Copyable(
              Text(
                [
                  _session.account.description,
                  uuidx.isMin(uuidx.fromString(_session.account.id)) ? "guest" : _session.account.id,
                ].firstWhere((v) => v.isNotEmpty, orElse: () => ''),
                style: theme.textTheme.bodyLarge,
                overflow: TextOverflow.ellipsis,
              ),
              help: ds.Hint(const Text('copy account id to clipboard')),
              onPressed: ds.decorated(
                ds.Copyable.copy(_session.account.id),
                (pending) => pending
                    .then(
                      (_) => ScaffoldMessenger.of(
                        context,
                      ).showSnackBar(const SnackBar(content: Text('Account ID copied'))),
                    )
                    .catchError(
                      (e) => ScaffoldMessenger.of(
                        context,
                      ).showSnackBar(const SnackBar(content: Text('Failed to copy account ID'))),
                    ),
              ),
            ),
            ds.Copyable(
              Text(
                [
                  _authn.profile.display,
                  _session.profile.display,
                  _fallbackUsername,
                ].firstWhere((v) => v.isNotEmpty, orElse: () => ''),
                style: theme.textTheme.bodyMedium,
                overflow: TextOverflow.ellipsis,
              ),
              help: ds.Hint(const Text('copy public key to clipboard')),
              onPressed: ds.decorated(
                ds.Copyable.copy(retro.public_key()),
                (pending) => pending
                    .then(
                      (_) => ScaffoldMessenger.of(
                        context,
                      ).showSnackBar(const SnackBar(content: Text('Public key copied'))),
                    )
                    .catchError(
                      (e) => ScaffoldMessenger.of(
                        context,
                      ).showSnackBar(const SnackBar(content: Text('Failed to copy public key'))),
                    ),
              ),
            ),
            Visibility.maintain(
              child: SizedBox(
                width: double.infinity,
                child: ds.LoadingButton(
                  disabled: context.session.current.isZero,
                  onPressed: () async {
                    return _openWebConsole();
                  },
                  Text("Web Console"),
                ),
              ),
              visible: context.developer.subscription && context.session.current.isNotZero,
            ),
          ],
        ),
      ),
    );
  }
}
