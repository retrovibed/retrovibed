import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart' as api;
import 'authenticated.dart';

typedef FnSessionCurrent = api.Session Function();
typedef FnSessionAuto = Future<api.Session> Function();

// captures the owner's functions, never a BuildContext, so it can be invoked
// after the originating widget has gone.
class SessionView {
  final FnSessionCurrent _current;
  final FnSessionAuto _auto;

  const SessionView(this._current, this._auto);

  // what is held now. not a dependency, does not refresh.
  api.Session get current => _current();

  // the session, refreshed first if it has expired.
  Future<api.Session> get auto => _auto();

  // the authorization option for the session token. resolved lazily per request.
  httpx.Option get request => httpx.Request.bearer(() => auto.then((s) => s.token));
}

extension SessionContext on BuildContext {
  // the view of the nearest Authenticated. not a dependency of the calling
  // widget, so its legal from initState and callbacks.
  SessionView get session => Authenticated.view(this);
}
