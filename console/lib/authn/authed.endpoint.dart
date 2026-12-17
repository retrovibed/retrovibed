import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta.dart' as _meta;
import 'authz.context.dart' as authn;
import 'cache.dart' as authn;
import 'endpoint.dart';

Future<_meta.AuthzResponse> _authzcurrent(BuildContext context, {String? host}) =>
    context.apimeta.authz.current(host: host);

// Scopes a device and its matching auth token together around a subtree, so
// a caller can target a specific (possibly remote) device without disturbing
// the app-root EndpointAuto/AuthzCache. Owns its ValueNotifier<Daemon>
// internally (mirroring how _meta.EndpointAuto owns `changed`) rather than
// taking one from the caller, so wrapping a subtree is a single,
// stateless-friendly widget.
class AuthedEndpoint extends StatefulWidget {
  final Widget child;
  final _meta.Daemon? initial;
  final authn.FnAuthzCurrent current;

  const AuthedEndpoint(
    this.child, {
    super.key,
    this.initial,
    this.current = _authzcurrent,
  });

  // the token of this daemon. it is its own marker, so context.authz.meta still
  // resolves the app-root token for descendants that want the default one (e.g. an
  // unrelated request against httpx.host() while nested under AuthedEndpoint).
  static authn.AuthzView<_meta.Token> token(BuildContext context) {
    return (context.dependOnInheritedWidgetOfExactType<authn.AuthzTokenData<authn.AuthzEndpoint>>() ??
            authn.AuthzTokenData.empty)
        .view;
  }

  // auth headers for fetching uri directly (e.g. images): the scoped token when
  // uri belongs to the enclosing AuthedEndpoint's daemon, otherwise the
  // app-host defaults.
  static Map<String, String>? headers(BuildContext context, String uri) {
    final daemon = context.endpoint.current;
    final bearer = token(context).current.bearer;
    if (daemon.hostname.isEmpty || bearer.isEmpty) return httpx.localheaders(uri);
    if (!uri.startsWith("https://${daemon.hostname}")) return httpx.localheaders(uri);
    return {"Authorization": bearer.toLowerCase().startsWith("bearer ") ? bearer : "bearer $bearer"};
  }

  @override
  State<AuthedEndpoint> createState() => _AuthedEndpoint();
}

class _AuthedEndpoint extends State<AuthedEndpoint> {
  final ValueNotifier<_meta.Daemon> _daemon = ValueNotifier(
    _meta.Daemon(),
  );

  @override
  void initState() {
    super.initState();
    _daemon.value = widget.initial ?? _meta.EndpointAuto.of(context)?.changed.value ?? _daemon.value;
    _daemon.addListener(_onDaemonChanged);
  }

  void _onDaemonChanged() => setState(() {});

  @override
  void dispose() {
    _daemon.removeListener(_onDaemonChanged);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Endpoint(
      endpoint: _daemon,
      authn.AuthzCache<authn.AuthzEndpoint>(
        key: ValueKey(_daemon.value.hostname),
        current: authn.AuthzCache.retrying(
          (context, {host}) => widget.current(context, host: host ?? _daemon.value.hostname),
        ),
        widget.child,
      ),
    );
  }
}

extension EndpointContext on BuildContext {
  Endpoint get endpoint {
    final scope = getInheritedWidgetOfExactType<Endpoint>();
    assert(scope != null, 'context.endpoint called with no AuthedEndpoint ancestor');
    return scope!;
  }
}
