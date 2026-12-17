import 'dart:async';
import 'dart:math' as math;

import 'package:faker/faker.dart';
import 'package:fixnum/fixnum.dart';
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:http/http.dart' as http;
import 'api.dart';

// data builders. kept apart from the api fakes below because those share names
// with the real api (media.download, discovered.download) and would shadow them.
class data {
  static Media media({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Media(
      id: id ?? faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.add(Duration(days: faker.randomGenerator.integer(10))).toIso8601String(),
      description: faker.internet.domainName(),
      mimetype: faker.randomGenerator.element([
        ...mimex.audios,
        ...mimex.images,
        ...mimex.videos,
      ]),
    );
  }

  static Download download({String? id}) {
    final bytes = faker.int64.random();
    return Download(
      media: media(id: id),
      bytes: bytes,
      downloaded: faker.int64.random(max: bytes.toInt()),
    );
  }

  static DownloadSearchResponse downloads(int count) {
    return DownloadSearchResponse(
      items: [
        download(id: uuidx.max())
          ..downloaded = faker.int64.fixed(75)
          ..bytes = faker.int64.fixed(100)
          ..initiatedAt = DateTime.now().toIso8601String()
          ..pausedAt = DateTime.now().toIso8601String(),
        download(id: uuidx.min())
          ..downloaded = faker.int64.fixed(100)
          ..bytes = faker.int64.fixed(100)
          ..completedAt = DateTime.now().toIso8601String(),
        ...List.generate(
          count,
          (i) => download(id: uuidx.withSuffix(i + 1)),
        ),
      ],
      next: DownloadSearchRequest(),
    );
  }
}

class media {
  static Future<MediaSearchResponse> search(
    MediaSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      MediaSearchResponse(
        next: req,
        items: List.generate(5, (i) => data.media(id: uuidx.withSuffix(i + 1))),
      ),
    );
  }

  static Future<MediaSearchResponse> empty(
    MediaSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MediaSearchResponse(next: req, items: []));
  }

  // does not resolve until pending completes, for asserting the loading state.
  static FnMediaSearch loading(Future<MediaSearchResponse> pending) {
    return (
      MediaSearchRequest req, {
      String? host,
      List<httpx.Option> options = const [],
    }) => pending;
  }

  // fails every call with cause, e.g. an http.Response for the httpx error handling.
  static FnMediaSearch failure(Object cause) {
    return (
      MediaSearchRequest req, {
      String? host,
      List<httpx.Option> options = const [],
    }) => Future.error(cause);
  }

  static Future<MediaFindResponse> random(
    MediaSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MediaFindResponse(media: data.media()));
  }

  static Future<MediaUpdateResponse> update(
    String id,
    Media upd, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MediaUpdateResponse(media: upd));
  }

  static Future<MediaUpdateResponse> metadatasync(
    String id,
    Media upd, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MediaUpdateResponse(media: upd));
  }

  static Future<MediaDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MediaDeleteResponse());
  }

  static Future<MediaUploadResponse> upload(
    http.AbortableMultipartRequest Function(String method, Uri url) mkreq,
  ) {
    return Future.syncValue(MediaUploadResponse());
  }

  static Future<http.StreamedResponse> download(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(http.StreamedResponse(Stream.empty(), 200));
  }
}

class discovered {
  static Future<DownloadSearchResponse> available(
    DownloadSearchRequest req, {
    List<httpx.Option> options = const [],
    String Function() endpoint = httpx.host,
  }) {
    return Future.syncValue(data.downloads(5));
  }

  static Future<DownloadSearchResponse> downloading(
    DownloadSearchRequest req, {
    List<httpx.Option> options = const [],
    String Function() endpoint = httpx.host,
  }) {
    return Future.syncValue(data.downloads(5));
  }

  static Future<DownloadSearchResponse> empty(
    DownloadSearchRequest req, {
    List<httpx.Option> options = const [],
    String Function() endpoint = httpx.host,
  }) {
    return Future.syncValue(DownloadSearchResponse(next: req, items: []));
  }

  static FnDownloadSearch loading(Future<DownloadSearchResponse> pending) {
    return (
      DownloadSearchRequest req, {
      List<httpx.Option> options = const [],
      String Function() endpoint = httpx.host,
    }) => pending;
  }

  static FnDownloadSearch failure(Object cause) {
    return (
      DownloadSearchRequest req, {
      List<httpx.Option> options = const [],
      String Function() endpoint = httpx.host,
    }) => Future.error(cause);
  }

  static Future<Stream<Download>> watch(
    String id, {
    List<httpx.Option> options = const [],
    String Function() endpoint = httpx.host,
  }) {
    // stays open for 30s like a live socket, a stream that closes at once makes the watcher reconnect in a loop,
    // so the download only changes once per 30s window.
    // feeds a progress update every 100ms, the download advancing from 0 to 100% across the window.
    final c = StreamController<Download>();
    final current = data.download(id: id)
      ..bytes = Int64(1000000000)
      ..downloaded = Int64(0)
      ..initiatedAt = DateTime.now().toIso8601String();
    const window = Duration(seconds: 30);
    const tick = Duration(milliseconds: 100);
    final step = current.bytes.toInt() ~/ (window.inMilliseconds ~/ tick.inMilliseconds);
    final ticker = Timer.periodic(tick, (_) {
      current.downloaded = Int64(math.min(current.downloaded.toInt() + step, current.bytes.toInt()));
      c.add(current.deepCopy());
    });
    final closer = Timer(window, () {
      ticker.cancel();
      c.close();
    });
    c.onCancel = () {
      ticker.cancel();
      closer.cancel();
    };
    c.add(current.deepCopy());
    return Future.syncValue(c.stream);
  }

  static Future<DownloadMetadataResponse> get(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(DownloadMetadataResponse());
  }

  static Future<DownloadUpdateResponse> update(
    String id,
    Download upd, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(DownloadUpdateResponse());
  }

  static Future<DownloadDeleteResponse> reset(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(DownloadDeleteResponse());
  }

  static Future<DownloadDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(DownloadDeleteResponse());
  }

  static Future<DownloadBeginResponse> download(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(DownloadBeginResponse());
  }

  static Future<MagnetCreateResponse> magnet(
    MagnetCreateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MagnetCreateResponse());
  }

  static Future<MediaUploadResponse> upload(
    http.AbortableMultipartRequest Function(String method, Uri url) mkreq,
  ) {
    return Future.syncValue(MediaUploadResponse());
  }

  static Future<MetadataSyncResponse> metadatasync(
    String id,
    Media upd, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MetadataSyncResponse());
  }
}
