import 'package:faker/faker.dart';
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media.dart' as media;
import 'api.dart';

extension type const RecentNamespace(int _) {
  RecentRecordRequest zero() {
    return RecentRecordRequest(
      id: faker.uuid.Int(faker.randomGenerator.integer(999)),
      media: media.Media(description: faker.internet.domainName()),
      duration: faker.int64.random(min: 999),
      position: faker.int64.random(max: 999),
      mimetype: faker.mimex.random(),
    );
  }

  Future<RecentSearchResponse> latest(
    RecentSearchRequest req, {
    String? host = null,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      RecentSearchResponse(
        items: [
          zero(),
          zero(),
          zero(),
          zero(),
          zero(),
          zero(),
        ],
      ),
    );
  }

  Future<RecentDeleteResponse> tombstone(
    String id, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      RecentDeleteResponse(),
    );
  }
}

abstract final class recent {
  static RecentNamespace get faked => const RecentNamespace(0);
}
