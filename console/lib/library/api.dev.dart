import 'package:faker/faker.dart';
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media.dart' as media;
import 'api.dart';

class known {
  static Known zero() {
    return Known(
      id: faker.uuid.Int(faker.randomGenerator.integer(999)),
      description: faker.internet.domainName(),
      mimetype: faker.mimex.random(),
      adult: false,
      released: faker.date.dateTimeBetween(DateTime(1980, 1, 1), DateTime(2069, 12, 31)).toIso8601String(),
    );
  }

  static Future<KnownSearchResponse> search(
    KnownSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownSearchResponse(next: req, items: List.generate(8, (_) => zero())));
  }

  static Future<KnownSearchResponse> empty(
    KnownSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownSearchResponse(next: req, items: []));
  }

  static Future<KnownMatchResponse> match(
    KnownMatchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownMatchResponse());
  }

  static Future<KnownLatestResponse> latest(
    KnownLatestRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownLatestResponse(next: req, items: List.generate(12, (_) => zero())));
  }

  static Future<KnownLatestResponse> latestEmpty(
    KnownLatestRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownLatestResponse(next: req, items: []));
  }

  static FnKnownLatest loading(Future<KnownLatestResponse> pending) {
    return (KnownLatestRequest req, {List<httpx.Option> options = const []}) => pending;
  }

  static FnKnownLatest failure(Object cause) {
    return (KnownLatestRequest req, {List<httpx.Option> options = const []}) => Future.error(cause);
  }

  static Future<KnownLookupResponse> get(
    String id, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownLookupResponse(known: zero()..id = id));
  }

  static Future<KnownCreateResponse> create(
    KnownCreateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(KnownCreateResponse(known: req.known));
  }
}

class recent {
  static RecentRecordRequest zero() {
    return RecentRecordRequest(
      id: faker.uuid.Int(faker.randomGenerator.integer(999)),
      media: media.Media(description: faker.internet.domainName()),
      duration: faker.int64.random(min: 999),
      position: faker.int64.random(max: 999),
      mimetype: faker.mimex.random(),
    );
  }

  static Future<RecentSearchResponse> latest(
    RecentSearchRequest req, {
    String? host = null,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      RecentSearchResponse(
        items: List.generate(6, (i) => zero()..id = faker.uuid.Int(i)),
      ),
    );
  }

  static Future<RecentSearchResponse> empty(
    RecentSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(RecentSearchResponse(items: []));
  }

  // never resolves until pending completes, for asserting the loading state.
  static FnRecent loading(Future<RecentSearchResponse> pending) {
    return (
      RecentSearchRequest req, {
      String? host,
      List<httpx.Option> options = const [],
    }) => pending;
  }

  // fails every call with cause, e.g. an http.Response for the httpx error handling.
  static FnRecent failure(Object cause) {
    return (
      RecentSearchRequest req, {
      String? host,
      List<httpx.Option> options = const [],
    }) => Future.error(cause);
  }

  static Future<RecentRecordResponse> record(
    RecentRecordRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(RecentRecordResponse());
  }

  static Future<WatchHistoryRecordResponse> history(
    WatchHistoryRecordRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(WatchHistoryRecordResponse());
  }

  static Future<RecentDeleteResponse> delete(
    String id, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      RecentDeleteResponse(),
    );
  }
}

class recommendations {
  static Future<RecommendationSearchResponse> latest(
    RecommendationSearchRequest req, {
    List<httpx.Option> options = const [],
  }) async {
    return Future.syncValue(
      RecommendationSearchResponse(
        items: List.generate(5, (i) => known.zero()..id = faker.uuid.Int(i)),
      ),
    );
  }

  static Future<RecommendationSearchResponse> empty(
    RecommendationSearchRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(RecommendationSearchResponse(items: []));
  }

  static FnRecommendationsSearch returning(List<Known> items) {
    return (
      RecommendationSearchRequest req, {
      List<httpx.Option> options = const [],
    }) => Future.syncValue(RecommendationSearchResponse(items: items));
  }

  static FnRecommendationsSearch loading(Future<RecommendationSearchResponse> pending) {
    return (
      RecommendationSearchRequest req, {
      List<httpx.Option> options = const [],
    }) => pending;
  }

  static FnRecommendationsSearch failure(Object cause) {
    return (
      RecommendationSearchRequest req, {
      List<httpx.Option> options = const [],
    }) => Future.error(cause);
  }

  static Future<RecommendationRefreshResponse> refresh(
    RecommendationRefreshRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(RecommendationRefreshResponse());
  }
}
