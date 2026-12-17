import 'dart:convert';

import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/community/community.pb.dart';

export 'package:retrovibed/community/community.pb.dart' show YouTubeStatus;

typedef FnYouTubeStatus = Future<YouTubeStatus> Function({List<httpx.Option> options});

typedef FnYouTubeUnlink = Future<void> Function({List<httpx.Option> options});

class YouTube {
  static Future<YouTubeStatus> status({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/integrations/youtube/status"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) => httpx.fromProto3JsonSafe(YouTubeStatus(), jsonDecode(v.body)));
  }

  static Future<void> unlink({
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.host(), "/integrations/youtube/token"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((_) {});
  }

  static Uri authUri({required String token}) {
    return Uri.https(httpx.metaendpoint(), "/oauth2/proxy/google/auth", {
      "token": token,
      "redirect_uri": Uri.https(httpx.host(), "/integrations/youtube/callback").toString(),
    });
  }
}
