import 'dart:convert';
import 'package:retrovibed/httpx.dart' as httpx;
import './storage.pb.dart';
export './storage.pb.dart';

typedef FnStorageGet = Future<StorageSettingsResponse> Function({List<httpx.Option> options});
typedef FnStorageCreate =
    Future<StorageSettingsResponse> Function(StorageSettingsResponse req, {List<httpx.Option> options});
typedef FnStorageDelete = Future<StorageSettingsResponse> Function({List<httpx.Option> options});

abstract class api {
  static Future<StorageSettingsResponse> get({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/s/storage/", {}),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(StorageSettingsResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<StorageSettingsResponse> create(
    StorageSettingsResponse req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/s/storage/", {}),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(req.toProto3Json()),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(StorageSettingsResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<StorageSettingsResponse> delete({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.host(), "/s/storage/", {}),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(StorageSettingsResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}
