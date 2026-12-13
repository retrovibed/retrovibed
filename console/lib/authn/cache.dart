import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as _meta;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authz.dart' as authz;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'authz.context.dart';

// the context is the cache's own, so a fetch can authenticate through whatever is above the cache.
typedef FnAuthzCurrent = Future<_meta.AuthzResponse> Function(BuildContext context, {String? host});

// markers naming which token an AuthzCache holds. descendants find the nearest
// cache of their marker, so a cache of another marker never shadows it.
class AuthzMeta {}

// the token of the cloud, authenticated by the signed in identity.
class AuthzCloud {}

// a device-scoped token for the daemon of an AuthedEndpoint.
class AuthzEndpoint {}

// K is the marker, it must be given explicitly: context.authz looks the cache up by it.
class AuthzCache<K> extends StatefulWidget {
  final Widget child;
  final FnAuthzCurrent current;

  // a gated cache fetches when mounted and covers its child with the loading and error state until
  // it has a token.
  final bool gate;

  const AuthzCache(this.child, {super.key, required this.current}) : gate = true;

  // fetches on the first auto() and never covers its child, for tokens whose service may be
  // unreachable without the app being unusable (e.g. the cloud).
  const AuthzCache.lazy(this.child, {super.key, required this.current}) : gate = false;

  static Future<_meta.AuthzResponse> fake(BuildContext context, {String? host}) {
    return fakeWith(_meta.Token())(context, host: host);
  }

  static FnAuthzCurrent fakeWith(_meta.Token token) {
    return (BuildContext context, {String? host}) {
      return Future.value(
        _meta.AuthzResponse(
          bearer: uuidx.min(),
          token: token..exp = fixnum.Int64(DateTime.now().millisecondsSinceEpoch + 3600000),
        ),
      );
    };
  }

  // the owning state, for tests to drive refresh().
  @visibleForTesting
  static _AuthzCache<K> of<K>(BuildContext context) {
    return context.findAncestorStateOfType<_AuthzCache<K>>() ?? _AuthzCache<K>();
  }

  // the Cached is built here, with its refresh, because the widget is what knows how to fetch.
  // loading and cause report the fetch to the boundary rendered by the state.
  // only failures are reported here, a fetched token is reported by view.changed.
  @override
  State<AuthzCache<K>> createState() {
    final loading = ValueNotifier<bool>(gate);
    final cause = ValueNotifier<Widget>(ds.Error.zero);
    // the refresh runs once the state is mounted, so it reads the state's context when it fetches.
    _AuthzCache<K>? state;
    final cached = authz.Cached(
      authz.Bearer(_meta.authz.pending, ""),
      authz.refresh(
        (_meta.Token c) {
          return current(state!.context)
              .then((v) => authz.Bearer(v.token, v.bearer))
              // payment required means there is nothing to authorize with: keep the current token, without a bearer.
              .catchError((e) => authz.Bearer(c, ""), test: httpx.ErrorsTest.paymentrequired)
              // lazy widgets just wrap and rethrow: the error is the caller's, this area ignores it.
              .catchError(
                (e) {
                  loading.value = false;
                  cause.value = ds.Errors.httpauto(e, onTap: () => cause.value = ds.Error.zero);
                  // rethrow instead of caching an empty bearer: leave
                  // `meta.current` untouched so the next fetch retries rather
                  // than handing callers a token that's guaranteed to fail.
                  throw e;
                },
                test: (e) => gate,
              );
        },
        (token, ts) => DateTime.fromMillisecondsSinceEpoch(token.exp.toInt() * 1000, isUtc: true).isBefore(ts),
      ),
    );
    return state = _AuthzCache<K>._(loading, cause, cached);
  }

  // wraps a fetch of the token of the local instance to retry the usual transient failures.
  static FnAuthzCurrent retrying(FnAuthzCurrent current) {
    return (BuildContext context, {String? host}) => httpx.withRetry(
      () => current(context, host: host),
      checks: const [
        ...httpx.RetryChecks.auto,
        httpx.RetryChecks.unauthorized,
      ],
      // we're talking to the local instance cheap.
      backoff: httpx.Backoff.constant(const Duration(milliseconds: 200)),
    );
  }
}

class AuthzTokenData<K> extends InheritedWidget {
  final AuthzView<_meta.Token> view;

  // Snapshot of view.current taken when this widget was built. the Cached is
  // mutated in place, so the view alone can never observe a refresh: comparing
  // this is what rebuilds the dependents of this widget (e.g. AuthedEndpoint.headers)
  // when the token resolves or changes.
  final authz.Bearer<_meta.Token> current;

  AuthzTokenData({required this.view, required super.child}) : current = view.current;

  // what a lookup resolves to when no cache of its marker is above it. there is nothing to
  // fetch a token from, so a fetch is refused as payment required rather than left pending.
  static final AuthzTokenData<Object> empty = AuthzTokenData<Object>(
    view: AuthzView.of(
      authz.Cached(
        authz.Bearer(_meta.authz.pending, ""),
        (old) => Future.error(http.Response("no authorization is available", 402)),
      ),
    ),
    child: const SizedBox(),
  );

  @override
  bool updateShouldNotify(AuthzTokenData<K> old) => view != old.view || current != old.current;
}

class _AuthzCache<K> extends State<AuthzCache<K>> {
  // a state that never fetches, what AuthzCache.of falls back to when there is no cache above it.
  _AuthzCache()
    : this._(
        ValueNotifier(true),
        ValueNotifier<Widget>(ds.Error.zero),
        authz.Cached(authz.Bearer(_meta.authz.pending, ""), authz.Cached.pending),
      );
  _AuthzCache._(this.loading, this.cause, this.meta) : view = AuthzView.of(meta);

  // not disposed: a fetch can outlive the state, and writing to a disposed notifier asserts.
  final ValueNotifier<bool> loading;
  final ValueNotifier<Widget> cause;
  final authz.Cached<_meta.Token> meta;
  final AuthzView<_meta.Token> view;

  // Mutates the existing Cached in place (current + refresh fn) rather than
  // replacing the `meta` field with a new instance. `Cached.auto()`'s lock
  // serializes overlapping fetches against this single shared object, so a
  // stale fetch started before this call can never resolve later and
  // clobber the newer result — there is no second object for it to miss.
  Future<authz.Bearer<_meta.Token>> refresh() {
    meta.current = authz.Bearer(_meta.authz.pending, "");
    return view.auto;
  }

  // a fetch yielded a new token: nothing is loading and any earlier failure is stale.
  // rebuilds so the AuthzTokenData is republished with the new token for its dependents.
  void _resolved() {
    loading.value = false;
    cause.value = ds.Error.zero;
    setState(() {});
  }

  @override
  void initState() {
    super.initState();
    assert(K != dynamic, 'AuthzCache needs an explicit marker, e.g. AuthzCache<AuthzMeta>');
    view.changed.addListener(_resolved);
    if (!widget.gate) return;
    _meta.EndpointAuto.of(context)?.changed.addListener(refresh);
    // fire-and-forget kickoff, routed through auto() so it shares the same
    // lock as every other caller instead of invoking the fetch directly:
    // success/failure are both already reported through loading and cause by
    // the refresh's catchError/then, so just log and swallow the rejection
    // here to avoid an unhandled-future warning.
    view.auto.catchError((e) {
      print("failed to refresh token cache ${e}");
      return authz.Bearer(_meta.authz.pending, "");
    });
  }

  @override
  void deactivate() {
    _meta.EndpointAuto.of(context)?.changed.removeListener(refresh);
    super.deactivate();
  }

  @override
  void dispose() {
    view.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AuthzTokenData<K>(
      view: view,
      child: ListenableBuilder(
        listenable: Listenable.merge([loading, cause]),
        builder: (context, _) => ds.LoadingBoundary(
          loading: loading.value,
          cause: cause.value,
          origin: '_AuthzCache',
          widget.child,
        ),
      ),
    );
  }
}
