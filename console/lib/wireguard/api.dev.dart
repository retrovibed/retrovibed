import 'dart:async';

import 'package:faker/faker.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart';

// data builders. kept apart from the api fakes below because those share names
// with the real api (wireguard) and would shadow them.
class data {
  static Wireguard wireguard({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Wireguard(
      id: id ?? faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.toIso8601String(),
      description: faker.internet.domainName(),
    );
  }
}

class wireguard {
  static Future<WireguardSearchResponse> get(WireguardSearchRequest req) {
    return Future.syncValue(
      WireguardSearchResponse(
        next: req,
        items: List.generate(3, (i) => data.wireguard(id: uuidx.withSuffix(i + 1))),
      ),
    );
  }

  static Future<WireguardSearchResponse> empty(WireguardSearchRequest req) {
    return Future.syncValue(WireguardSearchResponse(next: req, items: []));
  }

  static FnWireguardSearch loading(Future<WireguardSearchResponse> pending) {
    return (req) => pending;
  }

  static FnWireguardSearch failure(Object cause) {
    return (req) => Future.error(cause);
  }

  static Future<WireguardUploadResponse> upload(http.MultipartRequest Function(http.MultipartRequest req) mkreq) {
    return Future.syncValue(WireguardUploadResponse(wireguard: data.wireguard()));
  }

  static Future<WireguardCurrentResponse> current(WireguardNettype nettype) {
    return Future.syncValue(WireguardCurrentResponse(wireguard: data.wireguard(), online: false));
  }

  static Future<WireguardUpdateResponse> update(Wireguard wg, {List<httpx.Option> options = const []}) {
    return Future.syncValue(WireguardUpdateResponse(wireguard: wg));
  }

  static Future<WireguardTouchResponse> touch(String id, int nettype, {List<httpx.Option> options = const []}) {
    return Future.syncValue(WireguardTouchResponse(wireguard: data.wireguard(id: id)));
  }

  static Future<WireguardDeleteResponse> delete(String id) {
    return Future.syncValue(WireguardDeleteResponse(wireguard: data.wireguard(id: id)));
  }
}
