import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:qs_dart/qs_dart.dart' as qs;
import 'package:http/http.dart' as http;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/retrovibed.dart' as retro;
import './meta.authn.pb.dart';
import './meta.daemon.pb.dart';
import './meta.authz.pb.dart';
import './meta.profile.pb.dart';

export './meta.daemon.pb.dart';
export './meta.authz.pb.dart';
export './meta.authn.pb.dart';
export './meta.profile.pb.dart';

Future<HttpClientResponse> healthz({String? host}) async {
  final hostport = host ?? httpx.host();
  final c = HttpClient()..connectionTimeout = const Duration(seconds: 5);
  c.badCertificateCallback = (X509Certificate cert, String _host, int port) {
    final zhost = hostport.split(":").first;
    return zhost == _host;
  };

  return c
      .getUrl(Uri.https(hostport, "/healthz"))
      .then((req) {
        req.followRedirects = false;
        return req;
      })
      .then(httpx.dart_io_auto_error)
      .catchError((cause) {
        throw cause;
      });
}

// polls GET /healthz until the daemon answers 2xx, 32 attempts 250ms apart.
// throws TimeoutException if the daemon is not healthy within timeout.
Future<void> booting({Duration timeout = const Duration(seconds: 8)}) {
  return httpx
      .withRetry(healthz, maxRetries: 31, backoff: (_) => const Duration(milliseconds: 250))
      .then((_) {})
      .timeout(timeout);
}

Future<Authn> current({String? host}) {
  final hostport = host ?? httpx.host();
  return httpx
      .get(
        Uri.https(hostport, "/sso/"),
        options: [
          httpx.Content.urlencoded,
          httpx.Accept.json,
          httpx.Request.authorization(httpx.auto_bearer_host(host: hostport)),
        ],
      )
      .then((v) => httpx.fromProto3JsonSafe(Authn.create(), jsonDecode(v.body)));
}

Future<Session> register(Identity iden, {String? host}) {
  print("registering ${httpx.libraryhost(host: host)} -> ${iden}");
  return httpx
      .post(
        Uri.https(
          httpx.libraryhost(host: host),
          "/sso/register",
          qs.decode(qs.encode(iden.toProto3Json())),
        ),
        options: [
          httpx.Content.urlencoded,
          httpx.Accept.json,
          httpx.Request.bearer(
            () => Future.value(httpx.auto_bearer_host(host: host)),
          ),
        ],
      )
      .then((r) => httpx.fromProto3JsonSafe(Session.create(), jsonDecode(r.body)));
}

typedef FnDaemonsSearch = Future<DaemonSearchResponse> Function(DaemonSearchRequest req);
typedef FnDaemonsCreate = Future<DaemonCreateResponse> Function(DaemonCreateRequest req);
typedef FnDaemonsUpdate = Future<DaemonUpdateResponse> Function(String id, Daemon upd);
typedef FnDaemonsTouch = Future<DaemonDisableResponse> Function(String id);
typedef FnDaemonsReachable = Future<Daemon> Function(Daemon v);
typedef FnDaemonsConnectable = Future<Daemon> Function(Daemon v);
typedef FnDaemonsDelete = Future<DaemonDisableResponse> Function(String id);
typedef FnDaemonsDiscover = Future<Stream<Daemon>> Function({List<httpx.Option> options});
typedef FnDaemonsLatest = Future<DaemonLookupResponse> Function();

typedef FnProfilesSearch =
    Future<ProfileSearchResponse> Function(ProfileSearchRequest req, {List<httpx.Option> options});
typedef FnProfilesCreate =
    Future<ProfileCreateResponse> Function(ProfileCreateRequest req, {List<httpx.Option> options});
typedef FnProfilesFind = Future<ProfileLookupResponse> Function(String id, {List<httpx.Option> options});
typedef FnProfilesEnable = Future<ProfileUpdateResponse> Function(Profile current, {List<httpx.Option> options});
typedef FnProfilesUpdate =
    Future<ProfileUpdateResponse> Function(ProfileUpdateRequest req, {List<httpx.Option> options});
typedef FnProfilesDisable = Future<ProfileDisableResponse> Function(String id, {List<httpx.Option> options});

typedef FnAuthzCurrent = Future<AuthzResponse> Function({String? host});
typedef FnAuthzGet = Future<AuthzProfileResponse> Function(String id, {List<httpx.Option> options});
typedef FnAuthzGrant = Future<AuthzGrantResponse> Function(String id, Token token, {List<httpx.Option> options});
typedef FnAuthzRevoke = Future<AuthzRevokeResponse> Function(String id, {List<httpx.Option> options});

abstract class daemons {
  static DaemonSearchRequest request({int limit = 0}) => DaemonSearchRequest(limit: ds.Int64(limit));
  static DaemonSearchResponse response({DaemonSearchRequest? next}) =>
      DaemonSearchResponse(next: next ?? request(limit: 128), items: []);

  // the local daemon, used as a placeholder until a real one is resolved.
  static Daemon zero() => Daemon(hostname: httpx.localhost());

  static bool isLocalDevice(Daemon library) {
    final host = Uri.parse('https://${library.hostname}').host;
    final local = Uri.parse('https://${retro.local_device().hostname}').host;
    return host == 'localhost' || (InternetAddress.tryParse(host)?.isLoopback ?? false) || host == local;
  }

  static Future<DaemonSearchResponse> search(DaemonSearchRequest req) async {
    return http.Client()
        .get(
          Uri.https(
            httpx.localhost(),
            "/meta/d/",
            jsonDecode(jsonEncode(req.toProto3Json())),
          ),
          headers: {"Authorization": httpx.auto_bearer()},
        )
        .then(httpx.auto_error)
        .then((v) {
          return httpx.fromProto3JsonSafe(DaemonSearchResponse.create(), jsonDecode(v.body));
        });
  }

  static Future<DaemonCreateResponse> create(DaemonCreateRequest req) async {
    return http.Client()
        .post(
          Uri.https(httpx.localhost(), "/meta/d/"),
          headers: {"Authorization": httpx.auto_bearer()},
          body: jsonEncode(req.toProto3Json()),
        )
        .then(httpx.auto_error)
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DaemonCreateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<DaemonUpdateResponse> update(String id, Daemon upd) async {
    return http.Client()
        .post(
          Uri.https(httpx.localhost(), "/meta/d/${id}"),
          headers: {"Authorization": httpx.auto_bearer()},
          body: jsonEncode(DaemonUpdateRequest(daemon: upd).toProto3Json()),
        )
        .then(httpx.auto_error)
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DaemonUpdateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<DaemonUpdateResponse> download(String id, Daemon upd) async {
    return http.Client()
        .post(
          Uri.https(httpx.localhost(), "/meta/d/${id}"),
          headers: {"Authorization": httpx.auto_bearer()},
          body: jsonEncode(
            DaemonUpdateRequest(daemon: upd..downloads = true).toProto3Json(),
          ),
        )
        .then(httpx.auto_error)
        .then((v) {
          print("SIH ${v.body}");
          return Future.value(
            httpx.fromProto3JsonSafe(DaemonUpdateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<DaemonDisableResponse> touch(String id) async {
    final c = HttpClient();
    c.badCertificateCallback = (X509Certificate cert, String _host, int port) {
      return _host == "localhost" || _host == Platform.localHostname;
    };
    return c
        .putUrl(Uri.https(httpx.localhost(), "/meta/d/${id}"))
        .then((r) {
          r.headers.add("Authorization", httpx.auto_bearer());
          return r;
        })
        .then(httpx.dart_io_auto_error)
        .then((r) {
          return r.transform(utf8.decoder).join().then((body) {
            return httpx.fromProto3JsonSafe(DaemonDisableResponse.create(), jsonDecode(body));
          });
        });
  }

  // check if an already-persisted daemon is reachable, and touches it
  // server-side to update its heartbeat/last-seen state.
  static Future<Daemon> reachable(Daemon v) {
    return healthz(host: v.hostname)
        .then((_) => authz.current(host: v.hostname))
        .then((_) => daemons.touch(v.id))
        .then((_) => v)
        .timeout(const Duration(seconds: 5));
  }

  // check if a daemon is connectable, without touching any server-side
  // state. safe to call on a daemon that hasn't been created yet (no id).
  static Future<Daemon> connectable(Daemon v) {
    return healthz(
      host: v.hostname,
    ).then((_) => authz.current(host: v.hostname)).then((_) => v).timeout(const Duration(seconds: 5));
  }

  static Future<DaemonDisableResponse> delete(String id) async {
    return http.Client()
        .delete(
          Uri.https(httpx.localhost(), "/meta/d/${id}"),
          headers: {"Authorization": httpx.auto_bearer()},
        )
        .then(httpx.auto_error)
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DaemonDisableResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  // discover triggers a LAN mDNS scan on the connected daemon and streams
  // each discovered peer as it's found and persisted server-side.
  static Future<Stream<Daemon>> discover({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .websocket(
          Uri.https(httpx.localhost(), "/meta/d/discover"),
          options: [httpx.Request.authorization(httpx.auto_bearer()), ...options],
        )
        .then((socket) {
          return socket.transform(
            StreamTransformer.fromHandlers(
              handleData: (data, sink) {
                if (data is List<int>) {
                  sink.add(httpx.fromProto3JsonSafe(Daemon.create(), jsonDecode(utf8.decode(data))));
                } else {
                  sink.addError('deserialization failed data: $data');
                }
              },
            ),
          );
        });
  }

  static Future<DaemonLookupResponse> latest() async {
    return http.Client()
        .get(
          Uri.https(httpx.localhost(), "/meta/d/latest"),
          headers: {"Authorization": httpx.auto_bearer()},
        )
        .then(httpx.auto_error)
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DaemonLookupResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}

abstract class profiles {
  static ProfileSearchRequest request({
    int limit = 0,
    ProfileStatus status = ProfileStatus.ENABLED,
  }) => ProfileSearchRequest(limit: ds.Int64(limit), status: status.value);
  static ProfileSearchResponse response({ProfileSearchRequest? next}) =>
      ProfileSearchResponse(next: next ?? request(limit: 128), items: []);
  static ProfileSearchResponse pending({int? limit}) => ProfileSearchResponse(
    next: request(limit: limit ?? 128, status: ProfileStatus.PENDING),
    items: [],
  );

  static Future<ProfileSearchResponse> search(
    ProfileSearchRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(
            httpx.host(),
            "/meta/u12t/",
            qs.decode(qs.encode(req.toProto3Json())),
          ),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(ProfileSearchResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<ProfileCreateResponse> create(
    ProfileCreateRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/meta/u12t/"),
          body: jsonEncode(req.toProto3Json()),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(ProfileCreateResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<ProfileLookupResponse> find(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/meta/u12t/${id}"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(ProfileLookupResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<ProfileUpdateResponse> enable(
    Profile current, {
    List<httpx.Option> options = const [],
  }) async {
    final upd = current
      ..disabledAt = timex.inf.toIso8601String()
      ..disabledManuallyAt = timex.inf.toIso8601String()
      ..disabledPendingApprovalAt = timex.inf.toIso8601String();
    return httpx
        .patch(
          Uri.https(httpx.host(), "/meta/u12t/${current.id}"),
          body: jsonEncode(ProfileUpdateRequest(profile: upd).toProto3Json()),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(ProfileUpdateResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<ProfileUpdateResponse> update(
    ProfileUpdateRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .patch(
          Uri.https(httpx.host(), "/meta/u12t/${req.profile.id}"),
          body: jsonEncode(req.toProto3Json()),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(ProfileUpdateResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<ProfileDisableResponse> disable(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.host(), "/meta/u12t/${id}"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(ProfileDisableResponse.create(), jsonDecode(v.body)),
        );
  }
}

extension TokenAvailable on Token {
  // false for the pending placeholder and for a failed fetch, so callers must not claim
  // guest or account from localOnly while it is false.
  bool get available => exp > 0;
}

abstract class authz {
  // Placeholder token used while the real /meta/authz/ fetch is still in
  // flight. Defaults local_only to true so anything reading the token before
  // the real one lands fails safe (assumes guest, makes no remote calls)
  // instead of fails open. frozen because it is shared.
  static final Token pending = Token(localOnly: true)..freeze();

  // an authorization response for tests and previews: a bearer and the token, expiring in an hour.
  static Future<AuthzResponse> fake({String? host, Token? token}) {
    return Future.value(
      AuthzResponse(
        bearer: uuidx.min(),
        token: (token ?? Token())..exp = fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
      ),
    );
  }

  static Future<AuthzResponse> current({String? host}) {
    final hostport = host ?? httpx.host();
    final c = HttpClient();
    c.badCertificateCallback = (X509Certificate cert, String _host, int port) {
      final zhost = hostport.split(":").first;
      return zhost == _host;
    };
    return c
        .getUrl(Uri.https(hostport, "/meta/authz/"))
        .then((r) {
          r.headers.add(
            "Authorization",
            httpx.auto_bearer_host(host: hostport),
          );
          return r;
        })
        .then(httpx.dart_io_auto_error)
        .then((r) {
          return r.transform(utf8.decoder).join().then((body) {
            return httpx.fromProto3JsonSafe(AuthzResponse.create(), jsonDecode(body));
          });
        });
  }

  static Future<AuthzProfileResponse> get(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/meta/authz/${id}"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(AuthzProfileResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<AuthzGrantResponse> grant(
    String id,
    Token token, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/meta/authz/${id}"),
          body: jsonEncode(AuthzGrantRequest(token: token).toProto3Json()),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(AuthzGrantResponse.create(), jsonDecode(v.body)),
        );
  }

  static Future<AuthzRevokeResponse> revoke(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.host(), "/meta/authz/${id}"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then(
          (v) => httpx.fromProto3JsonSafe(AuthzRevokeResponse.create(), jsonDecode(v.body)),
        );
  }
}
