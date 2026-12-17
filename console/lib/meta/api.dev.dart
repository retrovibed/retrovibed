import 'dart:async';

import 'package:faker/faker.dart';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart';

// data builders. kept apart from the api fakes below because those share names
// with the real api (daemons, profiles, authz) and would shadow them.
class data {
  static Daemon daemon({String? id, String? hostname}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Daemon(
      id: id ?? faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.toIso8601String(),
      description: faker.internet.domainName(),
      hostname: hostname ?? "${faker.internet.domainName()}:9998",
    );
  }

  static Profile profile({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Profile(
      id: id ?? faker.guid.guid(),
      accountId: faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.toIso8601String(),
      display: faker.person.name(),
      email: faker.internet.email(),
    );
  }
}

class daemons {
  static Future<DaemonSearchResponse> search(DaemonSearchRequest req) {
    return Future.syncValue(
      DaemonSearchResponse(
        next: req,
        items: List.generate(3, (i) => data.daemon(id: uuidx.withSuffix(i + 1))),
      ),
    );
  }

  static Future<DaemonSearchResponse> empty(DaemonSearchRequest req) {
    return Future.syncValue(DaemonSearchResponse(next: req, items: []));
  }

  static FnDaemonsSearch loading(Future<DaemonSearchResponse> pending) {
    return (req) => pending;
  }

  static FnDaemonsSearch failure(Object cause) {
    return (req) => Future.error(cause);
  }

  static Future<DaemonCreateResponse> create(DaemonCreateRequest req) {
    return Future.syncValue(DaemonCreateResponse(daemon: req.daemon));
  }

  static Future<DaemonUpdateResponse> update(String id, Daemon upd) {
    return Future.syncValue(DaemonUpdateResponse(daemon: upd));
  }

  static Future<DaemonDisableResponse> touch(String id) {
    return Future.syncValue(DaemonDisableResponse());
  }

  static Future<Daemon> reachable(Daemon v) => Future.syncValue(v);

  static Future<Daemon> connectable(Daemon v) => Future.syncValue(v);

  static Future<DaemonDisableResponse> delete(String id) {
    return Future.syncValue(DaemonDisableResponse());
  }

  // a stream that never emits, devices are found by waiting.
  static Future<Stream<Daemon>> discover({List<httpx.Option> options = const []}) {
    return Future.syncValue(const Stream<Daemon>.empty());
  }

  static Future<DaemonLookupResponse> latest() {
    return Future.syncValue(DaemonLookupResponse(daemon: data.daemon(hostname: httpx.localhost())));
  }
}

class profiles {
  static Future<ProfileSearchResponse> search(
    ProfileSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      ProfileSearchResponse(
        next: req,
        items: List.generate(3, (i) => data.profile(id: uuidx.withSuffix(i + 1))),
      ),
    );
  }

  static Future<ProfileSearchResponse> empty(
    ProfileSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(ProfileSearchResponse(next: req, items: []));
  }

  static FnProfilesSearch loading(Future<ProfileSearchResponse> pending) {
    return (req, {options = const []}) => pending;
  }

  static FnProfilesSearch failure(Object cause) {
    return (req, {options = const []}) => Future.error(cause);
  }

  static Future<ProfileCreateResponse> create(
    ProfileCreateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(ProfileCreateResponse(profile: data.profile()));
  }

  static Future<ProfileLookupResponse> find(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(ProfileLookupResponse(profile: data.profile(id: id)));
  }

  static Future<ProfileUpdateResponse> enable(Profile current, {List<httpx.Option> options = const []}) {
    return Future.syncValue(ProfileUpdateResponse(profile: current));
  }

  static Future<ProfileUpdateResponse> update(
    ProfileUpdateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(ProfileUpdateResponse(profile: req.profile));
  }

  static Future<ProfileDisableResponse> disable(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(ProfileDisableResponse(profile: data.profile(id: id)));
  }
}

class authz {
  static Future<AuthzResponse> current({String? host}) {
    return Future.syncValue(
      AuthzResponse(
        bearer: uuidx.min(),
        token: Token()..exp = fixnum.Int64(DateTime.now().millisecondsSinceEpoch ~/ 1000 + 3600),
      ),
    );
  }

  static Future<AuthzProfileResponse> get(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(AuthzProfileResponse(token: Token()));
  }

  static Future<AuthzGrantResponse> grant(String id, Token token, {List<httpx.Option> options = const []}) {
    return Future.syncValue(AuthzGrantResponse(token: token));
  }

  static Future<AuthzRevokeResponse> revoke(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(AuthzRevokeResponse(token: Token()));
  }
}
