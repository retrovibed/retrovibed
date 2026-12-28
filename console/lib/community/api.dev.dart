import 'dart:async';

import 'package:faker/faker.dart';
import 'package:fixnum/fixnum.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/google/api.dart' as google;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart';

// data builders. kept apart from the api fakes below because those share names
// with the real api (publishing, communities, ...) and would shadow them.
class data {
  // the account of the faked session, communities built with it are owned by that session.
  static const String account = '00000000-0000-0000-0000-000000000001';

  static Community community({String? id, String? accountId, bool subscribed = false, bool hidden = false}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Community(
      id: id ?? faker.guid.guid(),
      accountId: accountId,
      hidden: hidden,
      subscribedAt: subscribed ? ts.toIso8601String() : null,
      createdAt: ts.toIso8601String(),
      updatedAt: ts.add(Duration(days: faker.randomGenerator.integer(10))).toIso8601String(),
      // in the future so the content display searches instead of resyncing (the resync fake is empty).
      nextSyncAt: DateTime.now().add(Duration(days: 1)).toIso8601String(),
      description: faker.internet.domainName(),
      mimetype: faker.randomGenerator.element([
        ...mimex.audios,
        ...mimex.images,
        ...mimex.videos,
      ]),
    );
  }

  static PublishedContent content({String? id, String? communityId}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    final contentID = id ?? faker.guid.guid();
    return PublishedContent(
      id: contentID,
      communityId: communityId ?? faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.toIso8601String(),
      publishedAt: ts.toIso8601String(),
      title: faker.lorem.words(4).join(' '),
      description: faker.lorem.sentence(),
      mimetype: faker.randomGenerator.element([...mimex.audios, ...mimex.videos]),
      bytes: Int64(faker.randomGenerator.integer(2000000000, min: 1000000)),
      magnetUri: "magnet:?xt=urn:btih:${faker.guid.guid().replaceAll('-', '')}&dn=${contentID}",
    );
  }

  static PluginPublisher publisher({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return PluginPublisher(
      id: id ?? faker.guid.guid(),
      description: faker.randomGenerator.element(["youtube", "peertube", "rss feed", "podcast"]),
      path: "/plugins/${faker.lorem.word()}",
      mimetype: "application/x-executable",
      createdAt: ts.toIso8601String(),
      updatedAt: ts.toIso8601String(),
    );
  }

  // a community with the publishers attached to it, the shape the socials api returns.
  static CommunitySocial social({String? communityId}) {
    final c = community(id: communityId);
    return CommunitySocial(
      community: c,
      publishers: List.generate(
        2,
        (_) => CommunityPublisher(
          id: faker.guid.guid(),
          communityId: c.id,
          publisherId: faker.guid.guid(),
          createdAt: c.createdAt,
          updatedAt: c.updatedAt,
          templateTitle: "{{.Title}}",
          templateDescription: "{{.Description}}",
        ),
      ),
    );
  }
}

class publishing {
  static Future<PublishContentResponse> publish(
    String cid,
    PublishContentRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PublishContentResponse(publishedContent: data.content(communityId: cid)));
  }

  static Future<PublishedContentSearchResponse> search(
    String id, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) {
    return Future.syncValue(
      PublishedContentSearchResponse(
        next: req,
        items: List.generate(3, (_) => data.content(communityId: id)),
      ),
    );
  }

  static Future<PublishedContentSearchResponse> empty(
    String id, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) {
    return Future.syncValue(PublishedContentSearchResponse(next: req, items: []));
  }

  static FnPublishingSearch loading(Future<PublishedContentSearchResponse> pending) {
    return (id, {options = const [], req}) => pending;
  }

  static FnPublishingSearch failure(Object cause) {
    return (id, {options = const [], req}) => Future.error(cause);
  }

  static Future<PublishContentDeleteResponse> tombstone(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PublishContentDeleteResponse(publishedContent: data.content(id: id)));
  }
}

class metrics {
  static Future<CommunityMetricsResponse> search(
    String id, {
    required DateTime startDate,
    required DateTime endDate,
    List<httpx.Option> options = const [],
  }) {
    final days = endDate.difference(startDate).inDays.clamp(1, 365);
    final now = DateTime.now().toIso8601String();
    return Future.syncValue(
      CommunityMetricsResponse(
        summary: CommunityMetric(
          id: faker.guid.guid(),
          communityId: id,
          periodStart: startDate.toIso8601String(),
          periodEnd: endDate.toIso8601String(),
          subscribers: faker.randomGenerator.integer(5000, min: 50),
        ),
        totalArchivers: faker.randomGenerator.integer(800, min: 10),
        items: List.generate(
          5,
          (_) => PublishedContentMetric(
            id: faker.guid.guid(),
            publishedContentId: faker.guid.guid(),
            periodStart: startDate.toIso8601String(),
            periodEnd: now,
            archivers: faker.randomGenerator.integer(200, min: 1),
            bytes: Int64(faker.randomGenerator.integer(1000000000, min: 1000000) * days),
            revenue: Int64(faker.randomGenerator.integer(5000)),
          ),
        ),
      ),
    );
  }

  static Future<MetricsSyncProgress> sync(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(MetricsSyncProgress(status: "complete"));
  }
}

class socials {
  static Future<SocialsSearchResponse> search(
    SocialsSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      SocialsSearchResponse(
        next: req,
        items: List.generate(3, (_) => data.social()),
      ),
    );
  }

  static Future<SocialsSearchResponse> empty(
    SocialsSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(SocialsSearchResponse(next: req, items: []));
  }

  static FnSocialsSearch loading(Future<SocialsSearchResponse> pending) {
    return (req, {options = const []}) => pending;
  }

  static FnSocialsSearch failure(Object cause) {
    return (req, {options = const []}) => Future.error(cause);
  }

  static Future<CommunityPublisherUpdateResponse> update(
    String id,
    CommunityPublisher compub, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(CommunityPublisherUpdateResponse(compub: compub));
  }

  static Future<CommunityPublisherEnableResponse> enable(
    String communityId,
    String publisherId, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      CommunityPublisherEnableResponse(
        compub: CommunityPublisher(communityId: communityId, publisherId: publisherId),
      ),
    );
  }

  static Future<CommunityPublisherDisableResponse> disable(
    String communityId,
    String publisherId, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      CommunityPublisherDisableResponse(
        compub: CommunityPublisher(communityId: communityId, publisherId: publisherId),
      ),
    );
  }
}

class communities {
  static Future<CommunitySearchResponse> search(
    CommunitySearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      CommunitySearchResponse(
        next: req,
        // a mix of communities owned by data.account and subscribed to, so both row kinds render.
        items: [
          data.community(accountId: data.account),
          data.community(accountId: faker.guid.guid(), subscribed: true),
          data.community(accountId: data.account),
          data.community(accountId: faker.guid.guid(), subscribed: true),
          data.community(accountId: faker.guid.guid()),
          data.community(accountId: data.account, hidden: true),
        ],
      ),
    );
  }

  static Future<CommunitySearchResponse> empty(
    CommunitySearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(CommunitySearchResponse(next: req, items: []));
  }

  static Stream<Community> discover(
    CommunitySearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return const Stream.empty();
  }

  static FnCommunitySearch loading(Future<CommunitySearchResponse> pending) {
    return (req, {options = const []}) => pending;
  }

  static FnCommunitySearch failure(Object cause) {
    return (req, {options = const []}) => Future.error(cause);
  }

  static Future<CommunityCreateResponse> create(
    CommunityCreateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(CommunityCreateResponse(community: req.community));
  }

  static Future<CommunityDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(CommunityDeleteResponse(community: data.community(id: id)));
  }

  static Future<CommunityUpdateResponse> update(
    String id,
    CommunityUpdateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(CommunityUpdateResponse(community: req.community));
  }

  static Future<PublishedContentSearchResponse> published(
    String cid, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) {
    return Future.syncValue(
      PublishedContentSearchResponse(
        next: req,
        items: List.generate(3, (_) => data.content(communityId: cid)),
      ),
    );
  }

  static Future<CommunitySubscribeResponse> subscribe(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(CommunitySubscribeResponse(community: data.community(id: id)));
  }

  static Future<PublishedContentSearchResponse> resync(
    String id, {
    List<httpx.Option> options = const [],
    PublishedContentSearchRequest? req,
  }) {
    return Future.syncValue(PublishedContentSearchResponse(next: req, items: []));
  }
}

class publishers {
  static Future<PluginPublisherSearchResponse> search(
    PluginPublisherSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      PluginPublisherSearchResponse(
        next: req,
        items: List.generate(3, (_) => data.publisher()),
      ),
    );
  }

  static Future<PluginPublisherSearchResponse> empty(
    PluginPublisherSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PluginPublisherSearchResponse(next: req, items: []));
  }

  static FnPublishersSearch loading(Future<PluginPublisherSearchResponse> pending) {
    return (req, {options = const []}) => pending;
  }

  static FnPublishersSearch failure(Object cause) {
    return (req, {options = const []}) => Future.error(cause);
  }

  static Future<PluginPublisherFindResponse> find(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PluginPublisherFindResponse(publisher: data.publisher(id: id)));
  }

  static Future<PluginPublisherCreateResponse> upload(
    String description,
    String mimetype,
    http.MultipartRequest Function(http.MultipartRequest req) mkreq, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      PluginPublisherCreateResponse(publisher: data.publisher()..description = description),
    );
  }

  static Future<PluginPublisherUpdateResponse> update(
    PluginPublisher publisher, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PluginPublisherUpdateResponse(publisher: publisher));
  }

  static Future<PluginPublisherCloneResponse> clone(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PluginPublisherCloneResponse(publisher: data.publisher()));
  }

  static Future<PluginPublisherDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(PluginPublisherDeleteResponse(publisher: data.publisher(id: id)));
  }
}

class publisherenvironment {
  static Future<String> get(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue("API_KEY=preview\nCHANNEL=retrovibed-preview\n");
  }

  static Future<String> update(
    String id,
    String content, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(content);
  }

  static Future<void> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(null);
  }
}

class youtube {
  static Future<google.YouTubeStatus> status({List<httpx.Option> options = const []}) {
    return Future.syncValue(google.YouTubeStatus(linked: true, id: "UC-retrovibed-preview"));
  }

  static Future<void> unlink({List<httpx.Option> options = const []}) {
    return Future.syncValue(null);
  }
}
