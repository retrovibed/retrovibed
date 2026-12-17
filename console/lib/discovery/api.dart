import 'dart:convert';
import 'package:retrovibed/torrents/torrent.pb.dart' show DiscoverySettings;
import 'package:retrovibed/httpx.dart' as httpx;

export 'package:retrovibed/torrents/torrent.pb.dart' show DiscoverySettings;

typedef FnDiscoverySettingsGet = Future<DiscoverySettings> Function({List<httpx.Option> options});
typedef FnDiscoverySettingsCreate =
    Future<DiscoverySettings> Function(DiscoverySettings req, {List<httpx.Option> options});

abstract class configuration {
  static Future<DiscoverySettings> get({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/s/discovery/", {}),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DiscoverySettings.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<DiscoverySettings> create(
    DiscoverySettings req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/s/discovery/", {}),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(req.toProto3Json()),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DiscoverySettings.create(), jsonDecode(v.body)),
          );
        });
  }
}
