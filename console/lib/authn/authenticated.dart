import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart' as api;
import 'authz.context.dart';
import 'api.scope.dart';

class Authenticated extends StatefulWidget {
  final Widget child;

  const Authenticated(this.child, {super.key});

  @override
  State<Authenticated> createState() => _AuthenticatedState();
}

class _AuthenticatedState extends State<Authenticated> with ds.Stateful, ds.LoadingState {
  DateTime _expires = DateTime.timestamp();
  api.Session current = api.sessions.zero();
  final ValueNotifier<api.Session> changed = ValueNotifier(api.sessions.zero());

  @override
  void dispose() {
    changed.dispose();
    super.dispose();
  }

  Future<api.Session> refresh() {
    if (_expires.isAfter(DateTime.timestamp())) {
      return Future.value(current);
    }

    // resolved once, the fetch outlives this call and the context may be gone by its later steps.
    final calls = SessionAPI.of(context);
    final meta = context.authz.meta;

    // a guest has no cloud session, and must not reach the cloud to get one. waits for the meta
    // token to resolve, until then it cannot be told apart from an account.
    return meta.auto.then<api.Session>((bearer) {
      if (bearer.token.localOnly) return api.sessions.zero();

      return httpx
          .withRetry<api.Session>(
            () => calls.login().then<api.Session>((v) {
              switch (v.profiles.length) {
                case 0:
                  return calls.signup();
                case 1:
                  return calls.current(v.profiles.first.token);
                default:
                  return Future.error(
                    new Exception("multiple profiles not currently supported"),
                  );
              }
            }),
          )
          .then(replace)
          // no deeppool token (e.g. the identity service is unreachable), continue without a session.
          .catchError(
            (Object _) => api.sessions.zero(),
            test: (Object e) => e is httpx.MissingTokenError,
          );
    });
  }

  api.Session replace(api.Session next) {
    setState(() {
      _expires = DateTime.fromMillisecondsSinceEpoch(
        (Duration(seconds: next.expires.toInt()) - Duration(seconds: 60)).inMilliseconds,
      );
      current = next;
    });
    changed.value = next;
    return next;
  }

  void _refresh() {
    refresh()
        .then((v) {
          setState(() {
            loading = false;
          });
        })
        .catchError((cause) {
          setState(() {
            loading = false;
            this.cause = ds.errors.http.auto(cause, onTap: _reseterr);
          });
        });
  }

  void _reseterr() {
    _refresh();
    setState(() {
      cause = ds.Cause.zero;
    });
  }

  @override
  void initState() {
    super.initState();
    // mounted while the meta token may still be pending, so wait for it to resolve.
    // a guest has no cloud session, and must not reach the cloud to get one.
    context.authz.meta.auto
        .then((v) {
          if (!v.token.localOnly) return _refresh();
          setState(() => loading = false);
        })
        .catchError((cause) {
          setState(() => loading = false);
        });
  }

  @override
  Widget build(BuildContext context) {
    // resolved here, the view is invoked after the originating widget may be gone.
    final meta = context.authz.meta;

    return SessionData(
      view: SessionView(
        () => current,
        refresh,
        replace,
        api: SessionAPI.of(context),
        changed: changed,
        meta: () => meta.refresh().then((_) {}),
      ),
      // a different profile is a new subtree: nothing below may hold on to the previous identity.
      child: KeyedSubtree(
        key: ValueKey(current.profile.id),
        child: ds.loading.Boundary(
          widget.child,
          loading: loading,
          cause: cause,
          origin: '_AuthenticatedState',
        ),
      ),
    );
  }
}
