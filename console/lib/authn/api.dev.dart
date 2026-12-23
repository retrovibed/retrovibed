import 'package:retrovibed/meta/api.dart' as meta;
import 'api.dart';

class session {
  // a registered-nowhere login: one empty profile, enough to get past the login gate.
  static Future<Authed> login() {
    return Future.syncValue(Authed(profiles: [Authn(token: "fake-token")]));
  }

  static Future<Session> signup() {
    return Future.syncValue(Session(token: "fake-token"));
  }

  static Future<Session> current(String token) {
    return Future.syncValue(Session(token: token));
  }

  static Future<meta.Authn> authn() {
    return Future.syncValue(meta.Authn());
  }

  static Future<void> logout() {
    return Future.syncValue(null);
  }
}
