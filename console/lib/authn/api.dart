import 'dart:convert';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta/api.dart' as meta;
import 'package:retrovibed/meta/meta.account.pb.dart';
import 'package:retrovibed/meta/meta.authn.pb.dart';
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.scope.dart';

export 'package:retrovibed/meta/meta.account.pb.dart';
export 'package:retrovibed/meta/meta.authn.pb.dart';

// reports whether this device already has credentials.
Future<bool> checkkey() {
  return Future.value(retro.public_key().isNotEmpty);
}

// (re)starts the daemon and waits until it is serving. the daemon reads the credentials
// when it starts, so it must be started again whenever they change. starting replaces
// a running daemon.
Future<void> startdaemon() {
  retro.daemon();
  return meta.booting();
}

// discards the identity and continues as a guest. the daemon is started again because it reads the
// credentials when it starts. a failed unseed leaves the identity in place, so no guest is created.
Future<void> logout() {
  return retro.unseed().then((_) => retro.guest()).then((_) => startdaemon());
}

Future<Session> current(String token) async {
  return httpx
      .get(
        Uri.https(httpx.metaendpoint(), "/authn/current"),
        options: [httpx.Request.authorization(httpx.bearer(token))],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(Session.create(), jsonDecode(v.body));
      });
}

Future<Session> otp({List<httpx.Option> options = const []}) async {
  return httpx
      .get(
        Uri.https(httpx.metaendpoint(), "/authn/otp"),
        options: options,
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(Session.create(), jsonDecode(v.body));
      });
}

Future<Authed> ssh() async {
  final token = httpx.deeppool_oauth2_bearer();
  return httpx
      .post(
        Uri.https(httpx.metaendpoint(), "/authn/ssh"),
        options: [httpx.Request.authorization(token)],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(Authed.create(), jsonDecode(v.body));
      });
}

Future<Session> signup() {
  return httpx
      .post(
        Uri.https(httpx.metaendpoint(), "/authn/signup"),
        options: [httpx.Request.authorization(httpx.deeppool_oauth2_bearer())],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(Session.create(), jsonDecode(v.body));
      });
}

extension accounts on Account {
  // an unloaded/unauthenticated account must never carry an empty id -
  // it would coincidentally equal other records whose account id also isn't
  // populated yet, producing a false-positive ownership match.
  static Account zero() => Account(id: uuidx.min());
}

extension sessions on Session {
  static Session zero() => Session(account: accounts.zero());

  // the session of the nearest Authenticated, refreshed first if it has expired.
  static Future<Session> auto(BuildContext context) => context.session.auto;

  bool get isZero {
    return !profile.hasId();
  }

  bool get isNotZero {
    return profile.hasId();
  }
}
