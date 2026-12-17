import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';
import 'package:synchronized/synchronized.dart';
import 'package:lru/lru.dart';
import 'package:qs_dart/qs_dart.dart' as qs;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:protobuf/protobuf.dart' as pb;
import 'package:retrovibed/design.kit/bytesx.dart';
import './meta.billing.pb.dart';

export './meta.billing.pb.dart';

typedef FnBillingLookup = Future<BillingLookupResponse> Function({List<httpx.Option> options});
typedef FnBillingCreate = Future<BillingCreateResponse> Function({List<httpx.Option> options});
typedef FnBillingSession = Future<BillingSessionResponse> Function(String plan, {List<httpx.Option> options});
typedef FnBillingPlans = Future<BillingPlansResponse> Function({List<httpx.Option> options});
typedef FnBillingAttribution = Future<AttributionTokenResponse> Function({List<httpx.Option> options});
typedef FnBillingConsumeAttribution =
    Future<AttributionConsumeResponse> Function(String token, {List<httpx.Option> options});
typedef FnBillingDelete = Future<void> Function({List<httpx.Option> options});
typedef FnBillingSubscribe = Future<BillingSubscribeResponse> Function(String plan);

final _lock = Lock();

final _cache = LruTypedDataCache<String, Uint8List>(
  capacity: 1,
  capacityInBytes: bytesx.MiB,
);

Future<T> cached<T extends pb.GeneratedMessage>(
  String id,
  Future<T> Function() fetch,
  T Function(List<int> bytes) factory,
) {
  return _lock.synchronized(() {
    final c = _cache[id];
    return c == null
        ? fetch().then((v) {
            _cache[id] = v.writeToBuffer();
            return v;
          })
        : Future.value(factory(c));
  });
}

Future<BillingLookupResponse> lookup({List<httpx.Option> options = const []}) {
  return httpx
      .get(
        Uri.https(httpx.metaendpoint(), "/m/b/"),
        options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(BillingLookupResponse.create(), jsonDecode(v.body));
      });
}

Future<BillingCreateResponse> create({List<httpx.Option> options = const []}) {
  return httpx
      .post(
        Uri.https(httpx.metaendpoint(), "/m/b/new"),
        options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(BillingCreateResponse.create(), jsonDecode(v.body));
      });
}

Future<BillingSessionResponse> session(
  String plan, {
  List<httpx.Option> options = const [],
}) {
  return httpx
      .get(
        Uri.https(
          httpx.metaendpoint(),
          "/m/b/session",
          qs.decode(
            qs.encode(BillingSessionRequest(plan: plan).toProto3Json()),
          ),
        ),
        options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(BillingSessionResponse.create(), jsonDecode(v.body));
      });
}

Future<BillingPlansResponse> plans({List<httpx.Option> options = const []}) {
  return httpx
      .get(
        Uri.https(httpx.metaendpoint(), "/m/b/plans"),
        options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(BillingPlansResponse.create(), jsonDecode(v.body));
      });
}

Future<AttributionTokenResponse> attribution({List<httpx.Option> options = const []}) {
  return httpx
      .get(
        Uri.https(httpx.metaendpoint(), "/m/b/attribution"),
        options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(AttributionTokenResponse.create(), jsonDecode(v.body));
      });
}

Future<AttributionConsumeResponse> consumeAttribution(
  String token, {
  List<httpx.Option> options = const [],
}) {
  if (token.isEmpty) return Future.value(AttributionConsumeResponse());
  return httpx
      .post(
        Uri.https(httpx.metaendpoint(), "/m/b/attribution"),
        body: jsonEncode({'token': token}),
        options: [httpx.Content.json, httpx.Accept.json, ...options],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(AttributionConsumeResponse.create(), jsonDecode(v.body));
      });
}

Future<void> delete({List<httpx.Option> options = const []}) {
  return httpx
      .delete(
        Uri.https(httpx.metaendpoint(), "/m/b/"),
        options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
      )
      .then((_) {});
}

Future<BillingSubscribeResponse> subscribe(String plan) {
  return httpx
      .get(
        Uri.https(
          httpx.metaendpoint(),
          "/m/b/subscribe",
          qs.decode(
            qs.encode(BillingSubscribeRequest(plan: plan).toProto3Json()),
          ),
        ),
        options: [httpx.Content.urlencoded, httpx.Accept.json],
      )
      .then((v) {
        return httpx.fromProto3JsonSafe(BillingSubscribeResponse.create(), jsonDecode(v.body));
      });
}
