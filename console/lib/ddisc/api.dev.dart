import 'dart:async';

import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media/ddisc.locate.pb.dart';
import 'api.dart';

class discoverynet {
  static Future<DiscoveryDownloadResponse> download(
    String id, {
    Discovery? discovery,
    bool autodownload = true,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(DiscoveryDownloadResponse());
  }

  // a search that finds nothing.
  static Future<Stream<Discovery>> locate(Locate req, {List<httpx.Option> options = const []}) {
    return Future.syncValue(const Stream<Discovery>.empty());
  }

  static FnDDiscDownload failure(Object cause) {
    return (id, {discovery, autodownload = true, options = const []}) => Future.error(cause);
  }
}
