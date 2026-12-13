import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart' as authnapi;

typedef FnSessionCurrent = authnapi.Session Function();
typedef FnSessionAuto = Future<authnapi.Session> Function();
typedef FnSessionReplace = void Function(authnapi.Session next);

// captures the owner's functions, never a BuildContext, so it can be invoked
// after the originating widget has gone.
class SessionView {
  final FnSessionCurrent _current;
  final FnSessionAuto _auto;
  final FnSessionReplace _replace;

  // the calls that fetch a session.
  final SessionAPI api;

  const SessionView(this._current, this._auto, this._replace, {this.api = SessionAPI.real});

  // what a lookup resolves to when no Authenticated is above it: the zero session.
  static final SessionView zero = SessionView(
    authnapi.sessions.zero,
    () => Future.value(authnapi.sessions.zero()),
    (next) {},
  );

  // swaps the held session for next, e.g. after the identity changed. everything below the
  // Authenticated is rebuilt, and remounted when the profile differs.
  void replace(authnapi.Session next) => _replace(next);

  // what is held now. not a dependency, does not refresh.
  authnapi.Session get current => _current();

  // the session, refreshed first if it has expired.
  Future<authnapi.Session> get auto => _auto();

  // the authorization option for the session token. resolved lazily per request.
  httpx.Option get request => httpx.Request.bearer(() => auto.then((s) => s.token));
}

// published by Authenticated. lookups are not dependencies, so it never notifies.
class SessionData extends InheritedWidget {
  final SessionView view;

  const SessionData({required this.view, required super.child, super.key});

  @override
  bool updateShouldNotify(SessionData old) => false;
}

// the calls that fetch a session, replaced by tests. without one above, the real calls are used.
class SessionAPI extends InheritedWidget {
  static const SessionAPI real = SessionAPI(child: SizedBox());

  // the nearest SessionAPI, or the real calls. not a dependency of the calling widget.
  static SessionAPI of(BuildContext context) => context.getInheritedWidgetOfExactType<SessionAPI>() ?? real;

  final Future<authnapi.Authed> Function() login;
  final Future<authnapi.Session> Function() signup;
  final Future<authnapi.Session> Function(String token) current;

  const SessionAPI({
    this.login = authnapi.ssh,
    this.signup = authnapi.signup,
    this.current = authnapi.current,
    required super.child,
    super.key,
  });

  @override
  bool updateShouldNotify(SessionAPI old) => false;
}

extension SessionContext on BuildContext {
  // the view of the nearest Authenticated. not a dependency of the calling
  // widget, so its legal from initState and callbacks.
  SessionView get session => getInheritedWidgetOfExactType<SessionData>()?.view ?? SessionView.zero;
}
