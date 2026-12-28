import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:http/http.dart' as http;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'community.pb.dart';
import 'community.metrics.pb.dart';
import 'community.publish.pb.dart';
import 'community.social.pb.dart';

export 'community.pb.dart';
export 'community.metrics.pb.dart';
export 'community.publish.pb.dart';
export 'community.social.pb.dart';

bool isStale(Community c) {
  return timex.now().isAfter(timex.iso8601(c.nextSyncAt));
}

typedef FnSubscribe = Future<CommunitySubscribeResponse> Function(String communityId, {List<httpx.Option> options});

typedef FnCommunitySearch =
    Future<CommunitySearchResponse> Function(
      CommunitySearchRequest req, {
      List<httpx.Option> options,
    });

typedef FnCommunitiesDiscover =
    Stream<Community> Function(
      CommunitySearchRequest req, {
      List<httpx.Option> options,
    });

typedef FnPublishingSearch =
    Future<PublishedContentSearchResponse> Function(
      String id, {
      List<httpx.Option> options,
      PublishedContentSearchRequest? req,
    });

typedef FnPublishingTombstone =
    Future<PublishContentDeleteResponse> Function(
      String id, {
      List<httpx.Option> options,
    });

typedef FnPublishingPublish =
    Future<PublishContentResponse> Function(
      String cid,
      PublishContentRequest req, {
      List<httpx.Option> options,
    });

typedef FnCommunitiesCreate =
    Future<CommunityCreateResponse> Function(
      CommunityCreateRequest req, {
      List<httpx.Option> options,
    });

typedef FnCommunitiesDelete =
    Future<CommunityDeleteResponse> Function(
      String id, {
      List<httpx.Option> options,
    });

typedef FnCommunitiesUpdate =
    Future<CommunityUpdateResponse> Function(
      String id,
      CommunityUpdateRequest req, {
      List<httpx.Option> options,
    });

typedef FnCommunitiesPublished =
    Future<PublishedContentSearchResponse> Function(
      String cid, {
      List<httpx.Option> options,
      PublishedContentSearchRequest? req,
    });

typedef FnCommunitiesSubscribe = FnSubscribe;

typedef FnCommunitiesResync =
    Future<PublishedContentSearchResponse> Function(
      String id, {
      List<httpx.Option> options,
      PublishedContentSearchRequest? req,
    });

typedef FnMetricsSearch =
    Future<CommunityMetricsResponse> Function(
      String id, {
      required DateTime startDate,
      required DateTime endDate,
      List<httpx.Option> options,
    });

typedef FnMetricsSync =
    Future<MetricsSyncProgress> Function(
      String id, {
      List<httpx.Option> options,
    });

typedef FnSocialsUpdate =
    Future<CommunityPublisherUpdateResponse> Function(
      String id,
      CommunityPublisher compub, {
      List<httpx.Option> options,
    });

typedef FnPublishersUpload =
    Future<PluginPublisherCreateResponse> Function(
      String description,
      String mimetype,
      http.MultipartRequest Function(http.MultipartRequest req) mkreq, {
      List<httpx.Option> options,
    });

typedef FnPublishersUpdate =
    Future<PluginPublisherUpdateResponse> Function(
      PluginPublisher publisher, {
      List<httpx.Option> options,
    });

typedef FnPublishersClone =
    Future<PluginPublisherCloneResponse> Function(
      String id, {
      List<httpx.Option> options,
    });

typedef FnPublishersDelete =
    Future<PluginPublisherDeleteResponse> Function(
      String id, {
      List<httpx.Option> options,
    });

typedef FnEnvironmentGet =
    Future<String> Function(
      String id, {
      List<httpx.Option> options,
    });

typedef FnEnvironmentUpdate =
    Future<String> Function(
      String id,
      String content, {
      List<httpx.Option> options,
    });

typedef FnEnvironmentDelete =
    Future<void> Function(
      String id, {
      List<httpx.Option> options,
    });

class publishing {
  static Future<PublishContentResponse> publish(
    String cid,
    PublishContentRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/p/$cid"),
          body: jsonEncode(req.toProto3Json()),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PublishContentResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<PublishedContentSearchResponse> search(
    String cid, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) async {
    req ??= PublishedContentSearchRequest();
    req.communityId = cid;
    if (req.limit.isZero) req.limit = fixnum.Int64(100);

    return httpx
        .get(
          Uri.https(
            httpx.host(),
            "/c/p/$cid",
            httpx.params(req.toProto3Json()),
          ),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PublishedContentSearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<PublishContentDeleteResponse> tombstone(
    String pid, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(
            httpx.host(),
            "/c/p/$pid",
          ),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PublishContentDeleteResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}

class metrics {
  static Future<CommunityMetricsResponse> search(
    String id, {
    required DateTime startDate,
    required DateTime endDate,
    List<httpx.Option> options = const [],
  }) async {
    final req = CommunityMetricsRequest(
      communityId: id,
      startDate: startDate.toIso8601String(),
      endDate: endDate.toIso8601String(),
    );
    return httpx
        .get(
          Uri.https(httpx.host(), "/c/m/$id", httpx.params(req.toProto3Json())),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityMetricsResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<MetricsSyncProgress> sync(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/m/$id"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(MetricsSyncProgress.create(), jsonDecode(v.body)),
          );
        });
  }
}

typedef FnSocialsSearch =
    Future<SocialsSearchResponse> Function(
      SocialsSearchRequest req, {
      List<httpx.Option> options,
    });

typedef FnSocialsEnable =
    Future<CommunityPublisherEnableResponse> Function(
      String communityId,
      String publisherId, {
      List<httpx.Option> options,
    });

typedef FnSocialsDisable =
    Future<CommunityPublisherDisableResponse> Function(
      String communityId,
      String publisherId, {
      List<httpx.Option> options,
    });

class socials {
  static Future<SocialsSearchResponse> search(
    SocialsSearchRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    if (req.limit.isZero) req.limit = fixnum.Int64(100);

    return httpx
        .get(
          Uri.https(httpx.host(), "/c/social/", httpx.params(req.toProto3Json())),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(SocialsSearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<CommunityPublisherUpdateResponse> update(
    String id,
    CommunityPublisher compub, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/social/${id}"),
          body: jsonEncode(CommunityPublisherUpdateRequest(compub: compub).toProto3Json()),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityPublisherUpdateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<CommunityPublisherEnableResponse> enable(
    String communityId,
    String publisherId, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/social/$communityId/publishers/$publisherId"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityPublisherEnableResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<CommunityPublisherDisableResponse> disable(
    String communityId,
    String publisherId, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.host(), "/c/social/$communityId/publishers/$publisherId"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityPublisherDisableResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}

class communities {
  static String canonicaluri(String v) {
    if (v.startsWith("https")) {
      return v;
    }

    return "https://${v.isEmpty ? 'example' : v}.community.retrovibe.space";
  }

  static String domain(String uri) {
    final host = Uri.tryParse(uri.trim())?.host ?? "";
    if (host.isEmpty) return uri;
    if (!host.endsWith("community.retrovibe.space")) return uri;
    return host.split(".").first;
  }

  static Future<CommunitySearchResponse> search(
    CommunitySearchRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(
            httpx.host(),
            "/c/",
            jsonDecode(jsonEncode(req.toProto3Json())),
          ),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunitySearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  // hosted searches deeppool itself, the device doesn't have to know the communities.
  static Future<CommunitySearchResponse> hosted(
    CommunitySearchRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.metaendpoint(), "/c/", jsonDecode(jsonEncode(req.toProto3Json()))),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunitySearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  // discover streams the communities found by deeppool, apple and the community plugins, they are known to the device
  // from then on. search only finds those. ends with an error when one of them failed.
  static Stream<Community> discover(
    CommunitySearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Stream.fromFuture(
      httpx.withRetry(
        () => httpx.websocket(
          Uri.https(httpx.host(), "/c/discover", jsonDecode(jsonEncode(req.toProto3Json()))),
          options: options,
        ),
      ),
    ).asyncExpand((socket) {
      return socket.transform(
        StreamTransformer.fromHandlers(
          handleData: (data, sink) {
            if (data is List<int>) {
              sink.add(httpx.fromProto3JsonSafe(Community.create(), jsonDecode(utf8.decode(data))));
            } else {
              sink.addError('deserialization failed data: $data');
            }
          },
          handleDone: (sink) {
            // private statuses are http statuses, see websocketx.PrivateStatus.
            final code = (socket.closeCode ?? 0) - 4000;
            if (code > 0) sink.addError(http.Response('', code));
            sink.close();
          },
        ),
      );
    });
  }

  static Future<CommunityCreateResponse> create(
    CommunityCreateRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.metaendpoint(), "/c/"),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(req.toProto3Json()),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityCreateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<CommunityDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.metaendpoint(), "/c/$id"),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(CommunityDeleteRequest.create().toProto3Json()),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityDeleteResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<CommunityUpdateResponse> update(
    String id,
    CommunityUpdateRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .put(
          Uri.https(httpx.metaendpoint(), "/c/$id"),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(req.toProto3Json()),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunityUpdateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<PublishedContentSearchResponse> published(
    String cid, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) async {
    req ??= PublishedContentSearchRequest();
    req.communityId = cid;
    req.sync = uuidx.min();
    if (req.limit.isZero) req.limit = fixnum.Int64(100);

    return httpx
        .get(
          Uri.https(
            httpx.metaendpoint(),
            "/p/sync",
            httpx.params(req.toProto3Json()),
          ),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PublishedContentSearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<CommunitySubscribeResponse> subscribe(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/${id}/subscribe"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(CommunitySubscribeResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<PublishedContentSearchResponse> resync(
    String id, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/$id/resync"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PublishedContentSearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}

typedef FnPublishersSearch =
    Future<PluginPublisherSearchResponse> Function(
      PluginPublisherSearchRequest req, {
      List<httpx.Option> options,
    });

typedef FnPublishersFind =
    Future<PluginPublisherFindResponse> Function(
      String id, {
      List<httpx.Option> options,
    });

/// The catalog of installed publisher plugins.
abstract class publishers {
  static Future<PluginPublisherSearchResponse> search(
    PluginPublisherSearchRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/c/publishers/", httpx.params(req.toProto3Json())),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PluginPublisherSearchResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  /// Resolves a single plugin. What a community publishes through is recorded
  /// as a publisher id, so the social screen reads each attached row this way
  /// rather than searching the catalog for rows it already knows the ids of.
  static Future<PluginPublisherFindResponse> find(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .get(
          Uri.https(httpx.host(), "/c/publishers/${id}"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PluginPublisherFindResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<http.MultipartFile> uploadable(
    String path,
    String name,
    String mimetype,
  ) {
    return File(path).length().then((total) => httpx.uploadable(path, name, mimetype, total));
  }

  /// mimetype is rejected when blank, and description is what the community
  /// publisher chips label themselves with, so both are always sent.
  static Future<PluginPublisherCreateResponse> upload(
    String description,
    String mimetype,
    http.MultipartRequest Function(http.MultipartRequest req) mkreq, {
    List<httpx.Option> options = const [],
  }) async {
    final client = http.Client();
    final r0 = mkreq(
      http.MultipartRequest("POST", Uri.https(httpx.host(), "/c/publishers/")),
    );
    r0.fields["description"] = description;
    r0.fields["mimetype"] = mimetype;

    return httpx.request(options).then((r) {
      r0.headers.addAll(r.headers);
      return client.send(r0).then(httpx.auto_error).then((v) {
        return v.stream.bytesToString().then((s) {
          return Future.value(
            httpx.fromProto3JsonSafe(PluginPublisherCreateResponse.create(), jsonDecode(s)),
          );
        });
      });
    });
  }

  /// Records the fields an operator owns. The whole publisher goes over the
  /// wire and the endpoint decides what it is allowed to change - id and path
  /// describe what is installed on disk - so a caller edits a field on the row
  /// it already holds and posts it back.
  static Future<PluginPublisherUpdateResponse> update(
    PluginPublisher publisher, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/publishers/${publisher.id}"),
          options: [httpx.Content.json, httpx.Accept.json, ...options],
          body: jsonEncode(PluginPublisherUpdateRequest(publisher: publisher).toProto3Json()),
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PluginPublisherUpdateResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  /// Installs a second identity for an already installed module: same plugin,
  /// its own configuration. There is nothing to send beyond the id.
  static Future<PluginPublisherCloneResponse> clone(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/publishers/${id}/clone"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PluginPublisherCloneResponse.create(), jsonDecode(v.body)),
          );
        });
  }

  static Future<PluginPublisherDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .delete(
          Uri.https(httpx.host(), "/c/publishers/${id}"),
          options: [httpx.Content.urlencoded, httpx.Accept.json, ...options],
        )
        .then((v) {
          return Future.value(
            httpx.fromProto3JsonSafe(PluginPublisherDeleteResponse.create(), jsonDecode(v.body)),
          );
        });
  }
}

/// Configuration for one installed publisher plugin, proxied as the raw
/// bytes of its .env sidecar - the same convention the search plugin
/// endpoints use, and for the same reason: parsing and re-serializing is a
/// client concern (see envfile.dart), the server never interprets it.
///
/// A GET returns the variables the plugin itself declares, with whatever
/// has been configured filled in over the top, so the editor can render a
/// form for a plugin the console knows nothing about.
abstract class publisherenvironment {
  static Future<String> get(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx.get(Uri.https(httpx.host(), "/c/publishers/environment/${id}"), options: options).then((v) => v.body);
  }

  static Future<String> update(
    String id,
    String content, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx
        .post(
          Uri.https(httpx.host(), "/c/publishers/environment/${id}"),
          options: options,
          body: content,
        )
        .then((v) => v.body);
  }

  static Future<void> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) async {
    return httpx.delete(Uri.https(httpx.host(), "/c/publishers/environment/${id}"), options: options).then((_) {});
  }
}
