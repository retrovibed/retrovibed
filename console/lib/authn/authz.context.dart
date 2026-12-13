import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authz.dart' as authz;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta.dart' as _meta;
import 'cache.dart';

// resolved lazily. captures a stable owner, never a BuildContext, so it can be
// invoked after the originating widget has gone.
typedef AuthzSource<T> = authz.Cached<T> Function();

class AuthzView<T> {
  final AuthzSource<T> source;

  // fires with the new bearer when a refresh yields a different token than the
  // last one seen. listen to it (ValueListenableBuilder) to rebuild when the
  // token resolves or changes. owned by the view, which its owner holds for its lifetime.
  final ValueNotifier<authz.Bearer<T>> changed;

  // what the cache holds before it has fetched, refresh returns to it.
  final authz.Bearer<T> _blank;

  AuthzView(this.source, authz.Bearer<T> initial) : _blank = initial, changed = ValueNotifier(initial);

  // a view over a Cached the owner never replaces.
  AuthzView.of(authz.Cached<T> cached) : this(() => cached, cached.current);

  void dispose() => changed.dispose();

  // snapshot of what is cached now; use auto for a refreshed-if-expired bearer.
  authz.Bearer<T> get current => source().current;

  T get token => current.token;

  // the only way to refresh. notifies changed when it yields a different token.
  // the cached is read when called, not when the view is built, so it survives
  // owners that replace their Cached on refresh.
  Future<authz.Bearer<T>> get auto => source().auto().then(_seen);

  // the identity behind the token changed: discard what is cached and fetch again. it queues
  // behind a fetch in flight, so that fetch cannot be what is left. notifies changed like auto.
  Future<authz.Bearer<T>> refresh() => source().renew(_blank).then(_seen);

  authz.Bearer<T> _seen(authz.Bearer<T> next) {
    final last = changed.value;
    if (next.token != last.token || next.bearer != last.bearer) changed.value = next;
    return next;
  }

  // the authorization header value, or blank when there is no bearer yet.
  Future<String> get bearer => auto.then((v) => v.bearer.isNotEmpty ? "bearer ${v.bearer}" : "");

  httpx.Option get request => httpx.Request.bearer(() => bearer);
}

class AuthzScope {
  final BuildContext context;
  const AuthzScope(this.context);

  // the view of the nearest AuthzCache. not a dependency of the calling
  // widget, so its legal from initState and callbacks.
  AuthzView<_meta.Token> get meta =>
      (context.getInheritedWidgetOfExactType<AuthzTokenData<AuthzMeta>>() ?? AuthzTokenData.empty).view;

  // the view of the nearest cloud AuthzCache. like meta, without one it is the pending view.
  AuthzView<_meta.Token> get cloud =>
      (context.getInheritedWidgetOfExactType<AuthzTokenData<AuthzCloud>>() ?? AuthzTokenData.empty).view;
}

extension AuthzContext on BuildContext {
  AuthzScope get authz => AuthzScope(this);
}
