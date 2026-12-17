import 'dart:convert';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import './meta.quota.pb.dart';

export './meta.quota.pb.dart';

typedef FnQuotasSearch = Future<QuotaSearchResponse> Function({List<httpx.Option> options});
typedef FnQuotasGet = Future<QuotaFindResponse> Function(String id, {List<httpx.Option> options});

abstract class api {
  static Future<QuotaSearchResponse> search({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.metaendpoint(), "/q/", {}),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(QuotaSearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<QuotaFindResponse> get(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.metaendpoint(), "/q/${id}", {}),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(QuotaFindResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}

extension Exts on Quota {
  ds.Int64 remaining() {
    return (this.credits + this.maximum + this.granted - this.consumed - this.reserved).clamp(
      ds.Int64.ZERO,
      ds.Int64.MAX_VALUE,
    );
  }

  ds.Int64 available() {
    return (this.credits + this.maximum + this.granted).clamp(ds.Int64.ZERO, ds.Int64.MAX_VALUE);
  }
}
