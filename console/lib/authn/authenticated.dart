import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'api.dart' as api;
import 'session.context.dart';

class Authenticated extends StatefulWidget {
  final Widget child;
  final Future<api.Authed> Function() apissh;
  final Future<api.Session> Function() apisignup;
  final Future<api.Session> Function(String token) apicurrent;

  const Authenticated(
    this.child, {
    super.key,
    this.apissh = api.ssh,
    this.apisignup = api.signup,
    this.apicurrent = api.current,
  });

  // the view of the nearest Authenticated, or the zero session view. use context.session.
  static SessionView view(BuildContext context) {
    final state = context.findAncestorStateOfType<_AuthenticatedState>();
    if (state == null) return SessionView(api.sessions.zero, () => Future.value(api.sessions.zero()));
    return SessionView(state.syncCurrent, state.current);
  }

  @override
  State<Authenticated> createState() => _AuthenticatedState();
}

class _AuthenticatedState extends State<Authenticated> with ds.LoadingState {
  DateTime _expires = DateTime.timestamp();
  api.Session _current = api.sessions.zero();

  api.Session syncCurrent() {
    return _current;
  }

  Future<api.Session> current() {
    if (_expires.isAfter(DateTime.timestamp())) {
      return Future.value(_current);
    }

    return widget
        .apissh()
        .then<api.Session>((v) {
          switch (v.profiles.length) {
            case 0:
              return widget.apisignup();
            case 1:
              return widget.apicurrent(v.profiles.first.token);
            default:
              return Future.error(
                new Exception("multiple profiles not currently supported"),
              );
          }
        })
        .then((v) {
          setState(() {
            _expires = DateTime.fromMillisecondsSinceEpoch(
              (Duration(seconds: v.expires.toInt()) - Duration(seconds: 60)).inMilliseconds,
            );
            _current = v;
          });
          return v;
        });
  }

  void _refresh() {
    current()
        .then((v) {
          setState(() {
            loading = false;
          });
        })
        .catchError((cause) {
          setState(() {
            loading = false;
            this.cause = ds.Errors.httpauto(cause, onTap: _reseterr);
          });
        });
  }

  void _reseterr() {
    _refresh();
    setState(() {
      cause = ds.Error.zero;
    });
  }

  @override
  void initState() {
    super.initState();
    _refresh();
  }

  @override
  Widget build(BuildContext context) {
    return ds.LoadingBoundary(
      widget.child,
      loading: loading,
      cause: cause,
      origin: '_AuthenticatedState',
    );
  }
}
