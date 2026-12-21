import 'dart:async';
import 'dart:convert';

import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media/ddisc.locate.pb.dart';
import 'package:retrovibed/media/media.pb.dart' as media;
import 'package:retrovibed/meta/meta.discovery.pb.dart';
import 'ddisc.discovery.pb.dart';

export 'ddisc.discovery.pb.dart';
export 'package:retrovibed/meta/meta.discovery.pb.dart';

typedef FnDiscoveryDiagnostics = Future<DiscoveryMetricsResponse> Function({List<httpx.Option> options});

typedef FnDDiscDownload =
    Future<DiscoveryDownloadResponse> Function(
      String id, {
      Discovery? discovery,
      bool autodownload,
      List<httpx.Option> options,
    });

typedef FnDDiscWatch =
    Future<Stream<media.Download>> Function(
      String id, {
      List<httpx.Option> options,
      String Function() endpoint,
    });

typedef FnDDiscLocate = Future<Stream<Discovery>> Function(Locate req, {List<httpx.Option> options});

abstract class sources {
  static const String random = "7ddf32e1-7a6a-c5ce-04a8-ecbf782ca509"; // md5 of RecommendationSourceRandom
  static const String discovered = "538416cf-3bc5-9332-670a-f4cae9485ebe"; // md5 of RecommendationSourceDiscovered
  static const String generative = "e15ee067-d8b5-a64b-ffd9-617121fa925b"; // md5 of RecommendationSourceGenerative
  static const String searchplugin = "ab1c952c-a77a-0bc1-3e23-68588d7a0c6e"; // md5 of RecommendationSourceSearch
}

abstract class api {
  static Future<DiscoveryDownloadResponse> download(
    String id, {
    Discovery? discovery,
    bool autodownload = true,
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/ddisc/discovery/download", {}),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(
            DiscoveryDownloadRequest(
              discovery: discovery ?? (Discovery.create()..id = id),
              autodownload: autodownload,
            ).toProto3Json(),
          ),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(DiscoveryDownloadResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  // watch follows the download of the discovery with the given id and streams its progress until it ends,
  // the last message is the finished download. it never starts one (see download): it follows the transfer
  // that is running, resumes one that stopped, or reports the current state. the daemon owns the transfer,
  // closing the stream leaves it running.
  static Future<Stream<media.Download>> watch(
    String id, {
    List<httpx.Option> options = const [],
    String Function() endpoint = httpx.host,
  }) async {
    final req = DiscoveryDownloadRequest(discovery: Discovery.create()..id = id);

    final socket = await httpx.websocket(
      Uri.https(endpoint(), "/ddisc/discovery/websocket", {}),
      options: options,
    );
    socket.add(jsonEncode(req.toProto3Json()));

    return socket.transform(
      StreamTransformer.fromHandlers(
        handleData: (data, sink) {
          if (data is List<int>) {
            sink.add(httpx.fromProto3JsonSafe(media.Download.create(), jsonDecode(utf8.decode(data))));
          } else {
            sink.addError('deserialization failed data: $data');
          }
        },
      ),
    );
  }

  // locate runs a live, ephemeral network search and streams each ranked
  // candidate as it's found; the server always re-sends the best candidate
  // as the final message before closing.
  static Future<Stream<Discovery>> locate(
    Locate req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .websocket(
          Uri.https(httpx.host(), "/ddisc/discovery/locate", httpx.params(req.toProto3Json())),
          options: options,
        )
        .then((socket) {
          return socket.transform(
            StreamTransformer.fromHandlers(
              handleData: (data, sink) {
                if (data is List<int>) {
                  sink.add(httpx.fromProto3JsonSafe(Discovery.create(), jsonDecode(utf8.decode(data))));
                } else {
                  sink.addError('deserialization failed data: $data');
                }
              },
            ),
          );
        });
  }
}

abstract class diagnostics {
  static Future<DiscoveryMetricsResponse> get({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/diagnostics/discovery/"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) => httpx.fromProto3JsonSafe(DiscoveryMetricsResponse(), jsonDecode(v.body)));
  }
}
