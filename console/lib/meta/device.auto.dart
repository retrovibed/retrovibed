import 'dart:io';
import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn/endpoint.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/retrovibed.dart' as retro;
import './api.dart' as api;
import './api.scope.dart';

class DaemonHttpOverrides extends HttpOverrides {
  DaemonHttpOverrides() {}
  @override
  HttpClient createHttpClient(SecurityContext? context) {
    return super.createHttpClient(context)
      ..badCertificateCallback = (X509Certificate cert, String host, int port) {
        final validated = host == "localhost" || host == Platform.localHostname || retro.validatecert(host, cert.der);
        return validated;
      };
  }
}

class EndpointAuto extends StatefulWidget {
  final Widget child;
  final void Function(api.Daemon v)? onTap;
  final Future<api.Session> Function(api.Identity, {String? host}) register;
  final Duration Function(int attempt)? backoff;

  const EndpointAuto(
    this.child, {
    super.key,
    this.onTap,
    this.register = api.register,
    this.backoff,
  });

  // the nearest EndpointAuto, or a zero control that holds the local daemon and
  // never resolves anything when there is no EndpointAuto ancestor.
  static EndpointControl of(BuildContext context) {
    return context.findAncestorStateOfType<_EndpointAuto>() ?? _EndpointZero();
  }

  @override
  State<StatefulWidget> createState() => _EndpointAuto();
}

// the surface of an EndpointAuto that descendants can use.
abstract class EndpointControl {
  ValueNotifier<api.Daemon> get changed;
  Future<void> setdaemon(api.Daemon? d);
  Future<void> refreshNoErrHandling(Future<api.Daemon> pending);
}

class _EndpointZero implements EndpointControl {
  @override
  final ValueNotifier<api.Daemon> changed = ValueNotifier<api.Daemon>(api.daemons.zero());

  @override
  Future<void> setdaemon(api.Daemon? d) => Future.value();

  @override
  Future<void> refreshNoErrHandling(Future<api.Daemon> pending) => Future.value();
}

class _EndpointAuto extends State<EndpointAuto>
    with WidgetsBindingObserver, ds.Stateful, ds.LoadingState
    implements EndpointControl {
  @override
  final ValueNotifier<api.Daemon> changed = ValueNotifier<api.Daemon>(
    api.Daemon(),
  );

  @override
  Future<void> setdaemon(api.Daemon? d) {
    if (d == null) return Future.value(null);
    return refresh(Future.value(d));
  }

  Future<api.Daemon> latest() {
    return httpx.withRetry(
      () => context.apimeta.daemons.latest().then((r) => r.daemon).catchError((e) {
        // no service known
        return httpx
            .withRetry(
              () => context.apimeta.daemons.create(
                api.DaemonCreateRequest(
                  daemon: api.Daemon(hostname: httpx.localhost()),
                ),
              ),
              backoff: widget.backoff,
            )
            .then((v) => v.daemon);
      }, test: httpx.ErrorsTest.err404),
      backoff: widget.backoff,
      checks: const [
        httpx.RetryChecks.missingtoken,
        httpx.RetryChecks.unauthorized,
        ...httpx.RetryChecks.auto,
      ],
    );
  }

  @override
  Future<void> refreshNoErrHandling(Future<api.Daemon> pending) {
    return pending
        .then((v) {
          return context.apimeta.daemons.reachable(v).catchError((e, _) {
            var c = Completer<api.Daemon>();
            setState(() {
              loading = false;
              cause = ds.errors.cause.unauthorized(
                e,
                onTap: () => this.cause = ds.Cause.zero,
                color: Color.fromRGBO(0, 0, 0, 0.80),
                message: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      "you've attempted to access a system you havent been granted access to yet.",
                    ),
                    Text("would you like to request access?"),
                    Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TextButton(onPressed: () => this.cause = ds.Cause.zero, child: Text('No')),
                        ds.LoadingButton(
                          Text("Yes"),
                          onPressed: () {
                            return httpx
                                .withRetry(
                                  () => widget.register(
                                    api.Identity.create()..display = retro.username(),
                                    host: v.hostname,
                                  ),
                                )
                                .then((r) {
                                  c.complete(v);
                                })
                                .catchError((e) {
                                  c.completeError(e);
                                });
                          },
                        ),
                      ],
                    ),
                  ],
                ),
              );
            });
            return c.future;
          }, test: httpx.ErrorsTest.unauthorized);
        })
        .then((v) {
          setState(() {
            httpx.set(v.hostname);
            changed.value = v;
          });
        });
  }

  // no daemon could be resolved automatically — default to the local daemon
  // rather than presenting a discovery/setup flow; the daemon picker lets
  // the user override this afterwards.
  void _defaultLocal() {
    final v = api.Daemon(hostname: httpx.localhost());
    setState(() {
      httpx.set(v.hostname);
      changed.value = v;
    });
  }

  Future<void> refresh(Future<api.Daemon> pending) {
    setState(() {
      loading = true;
    });
    return refreshNoErrHandling(pending)
        .catchError((e) {
          // no service known
          _defaultLocal();
        }, test: httpx.ErrorsTest.err404)
        .catchError((e) {
          setState(() {
            cause = ds.errors.cause.unauthorized(
              e,
              onTap: () => this.cause = ds.Cause.zero,
              message: Text(
                "you've attempted to access a service you havent been granted access to yet.",
              ),
            );
          });
        }, test: httpx.ErrorsTest.forbidden)
        .catchError((e) {
          // profile is pending approval.
          setState(() {
            cause = ds.errors.cause.unauthorized(
              e,
              onTap: () => this.cause = ds.Cause.zero,
              color: Color.fromRGBO(0, 0, 0, 0.80),
              message: Text(
                "you've not yet been approved to access this library",
              ),
            );
          });
        }, test: httpx.ErrorsTest.conflict)
        .catchError((e) {
          _defaultLocal();
        }, test: ds.errors.network.offline)
        .catchError((e) {
          _defaultLocal();
        }, test: ds.errors.network.dnsresolution)
        .catchError((e) {
          _defaultLocal();
        })
        .whenComplete(() {
          setState(() {
            loading = false;
          });
        });
  }

  @override
  void initState() {
    super.initState();
    refresh(latest());
  }

  @override
  Widget build(BuildContext context) {
    return authn.Endpoint(
      endpoint: changed,
      ds.loading.Boundary(
        widget.child,
        loading: loading,
        cause: cause,
        origin: '_EndpointAuto',
      ),
    );
  }
}
