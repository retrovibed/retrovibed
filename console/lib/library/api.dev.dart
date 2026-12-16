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

  static Future<RecentDeleteResponse> tombstone(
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
  static RecentRecordRequest zero() {
    return RecentRecordRequest(
      id: faker.uuid.Int(faker.randomGenerator.integer(999)),
      media: media.Media(description: faker.internet.domainName()),
      duration: faker.int64.random(min: 999),
      position: faker.int64.random(max: 999),
      mimetype: faker.mimex.random(),
    );
  }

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

  static Future<RecommendationRefreshResponse> refresh(
    RecommendationRefreshRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(RecommendationRefreshResponse());
  }
}
